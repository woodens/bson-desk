package scripts

import (
	"context"
	"errors"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestRunRejectsTampering(t *testing.T) {
	for _, change := range []func(*Plan){
		func(p *Plan) { p.Source += "db.dropDatabase();" },
		func(p *Plan) { p.Steps[0].Source = "db.dropDatabase();" },
		func(p *Plan) { p.Phrase = "RUN SCRIPT something-else" },
	} {
		plan, err := PreviewFile(scriptFile(t, "print('original');"))
		if err != nil {
			t.Fatal(err)
		}
		change(plan)
		result, err := Run(context.Background(), "mongodb://127.0.0.1:1", "test", plan, RunOptions{
			BeforeStep: func(context.Context, int) error { t.Fatal("tampered script reached step gate"); return nil },
		})
		if err == nil || !strings.Contains(err.Error(), "preview has changed") || result.StepsCompleted != 0 {
			t.Fatalf("tampered plan: %+v, %v", result, err)
		}
	}
}

func TestMongoRun(t *testing.T) {
	if os.Getenv("BSON_DESK_TEST_MONGOSH") == "" {
		t.Skip("set BSON_DESK_TEST_MONGOSH=1 for a disposable local mongod and real mongosh")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	uri := testMongo(t, ctx)
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal("initialize local MongoDB client")
	}
	t.Cleanup(func() { _ = client.Disconnect(context.Background()) })
	db := client.Database("bson_desk_scripts")
	const password = "test-SECRET@p:a%"
	if err := db.RunCommand(ctx, bson.D{{Key: "createUser", Value: "script_runner"}, {Key: "pwd", Value: password}, {Key: "roles", Value: bson.A{"readWrite"}}}).Err(); err != nil {
		t.Fatal("create disposable test user")
	}
	authURI := strings.Replace(uri, "mongodb://", "mongodb://"+url.UserPassword("script_runner", password).String()+"@", 1) + "&authSource=" + db.Name()
	count := func() int64 {
		t.Helper()
		n, err := db.Collection("items").CountDocuments(ctx, bson.D{})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	preview := func(t *testing.T, source string) *Plan {
		t.Helper()
		path := scriptFile(t, source)
		plan, err := PreviewFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("throw Error('unconfirmed file');"), 0600); err != nil {
			t.Fatal(err)
		}
		return plan
	}

	t.Run("scope snapshot gates and redaction", func(t *testing.T) {
		if _, err := os.Stat("/opt/homebrew/bin/mongosh"); err == nil {
			t.Setenv("PATH", t.TempDir())
		}
		plan := preview(t, `"use strict";
const items = db.getCollection('items');
const id = 'kept-across-steps';
function makeDoc() { return {_id: id} }
items.insertOne(makeDoc());
print(EJSON.stringify(await items.findOne({_id: id})));
const target = db.getMongo().getURI();
const fs = require('node:fs');
const proc = require('node:process');
if (proc.argv.some(arg => arg.includes(target)) || Object.values(proc.env).some(value => value.includes(target))) throw Error('connection URI in process metadata');
if (['runner.js', 'snapshot.js'].some(file => fs.readFileSync(file, 'utf8').includes(target))) throw Error('connection URI in snapshot');
if (!config.get('disableLogging')) throw Error('mongosh logging is enabled');
print(db.getMongo().getURI());
print('test-SECRET@p:a%');`)
		var seen []int
		var streamed strings.Builder
		result, err := Run(ctx, authURI, db.Name(), plan, RunOptions{
			BeforeStep: func(_ context.Context, step int) error {
				seen = append(seen, step)
				if step == 4 && count() != 0 || step == 5 && count() != 1 {
					return errors.New("operation crossed its approval boundary")
				}
				return nil
			},
			Output: func(s string) { streamed.WriteString(s) },
		})
		if err != nil || result.ExitCode != 0 || result.Canceled || result.StepsCompleted != len(plan.Steps) {
			t.Fatalf("run: %+v, %v", result, err)
		}
		if len(seen) != len(plan.Steps) || result.Output != streamed.String() {
			t.Fatalf("gate or output mismatch: %v, %+v", seen, result)
		}
		for i, step := range seen {
			if i != step {
				t.Fatalf("unexpected step sequence: %v", seen)
			}
		}
		if !strings.Contains(result.Output, "kept-across-steps") || strings.Count(result.Output, "[redacted]") != 2 {
			t.Fatalf("missing expected output: %q", result.Output)
		}
		if strings.Contains(result.Output, "test-SECRET") || strings.Contains(result.Output, "mongodb://") {
			t.Fatal("credentials reached captured output")
		}
	})

	t.Run("decline before write", func(t *testing.T) {
		declined := errors.New("declined")
		plan := preview(t, `const items = db.getCollection('items'); items.insertOne({_id: 'declined'});`)
		before := count()
		result, err := Run(ctx, uri, db.Name(), plan, RunOptions{BeforeStep: func(_ context.Context, i int) error {
			if i == 1 {
				return declined
			}
			return nil
		}})
		if !errors.Is(err, declined) || !result.Canceled || result.StepsCompleted != 1 || count() != before {
			t.Fatalf("decline: %+v, %v", result, err)
		}
	})

	t.Run("cancel running shell", func(t *testing.T) {
		runCtx, stop := context.WithCancel(ctx)
		defer stop()
		plan := preview(t, `print('ready'); while (true) {} db.items.insertOne({_id: 'not-run'});`)
		before := count()
		result, err := Run(runCtx, uri, db.Name(), plan, RunOptions{
			Output: func(s string) {
				if strings.Contains(s, "ready") {
					stop()
				}
			},
		})
		if !errors.Is(err, context.Canceled) || !result.Canceled || result.StepsCompleted > 1 || count() != before {
			t.Fatalf("cancel: %+v, %v", result, err)
		}
	})

	t.Run("failure stops and output stays bounded", func(t *testing.T) {
		plan := preview(t, `print('x'.repeat(200000) + 'test-SECRET@p:a%'); print('next'); throw Error('failure'); db.items.insertOne({_id: 'not-run'});`)
		before := count()
		result, err := Run(ctx, authURI, db.Name(), plan, RunOptions{})
		if err == nil || result.ExitCode == 0 || result.StepsCompleted != 2 || count() != before {
			t.Fatalf("failure: %+v, %v", result, err)
		}
		if len(result.Output) > 128*1024 || strings.Contains(result.Output, "test-SECRET") || !strings.Contains(result.Output, "failure") {
			t.Fatalf("invalid bounded output: %d bytes", len(result.Output))
		}
	})
}

func testMongo(t *testing.T, ctx context.Context) string {
	t.Helper()
	bin, err := exec.LookPath("mongod")
	if err != nil {
		t.Fatal("install mongod to run integration tests")
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	_ = listener.Close()
	dir := t.TempDir()
	cmd := exec.CommandContext(ctx, bin, "--dbpath", dir, "--bind_ip", "127.0.0.1", "--port", port, "--nounixsocket", "--logpath", filepath.Join(dir, "mongod.log"))
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	uri := "mongodb://127.0.0.1:" + port + "/?directConnection=true&serverSelectionTimeoutMS=3000"
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal("initialize local MongoDB readiness client")
	}
	defer client.Disconnect(context.Background())
	if err := client.Ping(ctx, nil); err != nil {
		log, _ := os.ReadFile(filepath.Join(dir, "mongod.log"))
		t.Fatalf("local mongod did not start: %v\n%s", err, log)
	}
	return uri
}
