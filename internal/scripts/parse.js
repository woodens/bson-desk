(function (source) {
  let program;
  try {
    program = acorn.parse(source, {
      ecmaVersion: 'latest', sourceType: 'script', allowAwaitOutsideFunction: true,
      allowHashBang: true, locations: true
    });
  } catch (error) {
    // Parser diagnostics can quote source, so only return the location.
    return {Error: error.loc ? `Invalid JavaScript at line ${error.loc.line}, column ${error.loc.column + 1}` : 'Invalid JavaScript'};
  }
  if (program.body.length > 10000) return {Error: 'Script exceeds 10000 top-level statements'};

  function name(node) {
    if (node.type === 'Identifier') return node.name;
    if (node.type === 'ChainExpression') return name(node.expression);
    if (node.type === 'MemberExpression') {
      if (!node.computed) return node.property.name;
      if (node.property.type === 'Literal') return node.property.value;
    }
  }
  function warnings(statement) {
    const found = new Set();
    const stack = [statement];
    while (stack.length) {
      const node = stack.pop();
      if (node.type === 'CallExpression' || node.type === 'NewExpression') {
        const call = name(node.callee);
        if (['drop', 'dropDatabase', 'dropIndexes', 'eval', 'load', 'require', 'connect', 'Mongo'].includes(call)) found.add(call);
        if (call === 'deleteMany' && node.arguments[0]?.type === 'ObjectExpression' && !node.arguments[0].properties.length) found.add('deleteMany({})');
      }
      const keys = Object.keys(node);
      for (let i = keys.length - 1; i >= 0; i--) {
        const child = node[keys[i]];
        if (Array.isArray(child)) {
          for (let j = child.length - 1; j >= 0; j--) {
            if (child[j]?.type) stack.push(child[j]);
          }
        } else if (child?.type) stack.push(child);
      }
    }
    return Array.from(found);
  }

  return {
    Strict: program.body.some(statement => statement.directive === 'use strict'),
    Steps: program.body.map(statement => ({
      Start: statement.start, End: statement.end, Line: statement.loc.start.line, Warnings: warnings(statement)
    }))
  };
});
