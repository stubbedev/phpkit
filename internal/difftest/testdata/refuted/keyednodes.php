<?php

use PhpParser\Node;
use PhpParser\Node\Expr;
use PhpParser\Node\Stmt;
use PhpParser\NodeTraverser;
use PhpParser\PrettyPrinter\Standard;

$body = ['first' => new Stmt\Nop(), 7 => new Stmt\Nop()];
$params = ['first' => new Node\Param(new Expr\Variable('a')), 7 => new Node\Param(new Expr\Variable('b'))];
$items = ['first' => new Node\ArrayItem(new Expr\Variable('a')), 7 => new Node\ArrayItem(new Expr\Variable('b'))];
$condition = new Expr\Variable('c');
$nodes = [
    [new Stmt\Case_(null, $body), 'stmts', $body],
    [new Stmt\Catch_([new Node\Name('E')], null, $body), 'stmts', $body],
    [new Stmt\Class_('A', ['stmts' => $body]), 'stmts', $body],
    [new Stmt\Do_($condition, $body), 'stmts', $body],
    [new Stmt\ElseIf_($condition, $body), 'stmts', $body],
    [new Stmt\Else_($body), 'stmts', $body],
    [new Stmt\Finally_($body), 'stmts', $body],
    [new Stmt\For_(['stmts' => $body]), 'stmts', $body],
    [new Stmt\Foreach_($condition, $condition, ['stmts' => $body]), 'stmts', $body],
    [new Stmt\If_($condition, ['stmts' => $body]), 'stmts', $body],
    [new Stmt\Interface_('A', ['stmts' => $body]), 'stmts', $body],
    [new Stmt\Trait_('A', ['stmts' => $body]), 'stmts', $body],
    [new Stmt\TryCatch($body, []), 'stmts', $body],
    [new Stmt\While_($condition, $body), 'stmts', $body],
    [new Expr\ArrowFunction(['params' => $params, 'expr' => $condition]), 'params', $params],
    [new Expr\Closure(['params' => $params]), 'params', $params],
    [new Expr\ShellExec(['first' => new Node\InterpolatedStringPart('a'), 7 => $condition]), 'parts', null],
    [new Expr\Array_($items), 'items', $items],
    [new Expr\List_($items), 'items', $items],
];
foreach ($nodes as [$node, $name, $given]) {
    $declared = new \ReflectionProperty($node, $name);
    if (!preg_match('/@var \S+\[\] /', $declared->getDocComment()) || $given !== null && $node->$name !== $given) {
        return false;
    }
    $keys = array_keys($node->$name);
    [$traversed] = (new NodeTraverser())->traverse([$node]);
    if ($keys !== ['first', 7] || array_keys($traversed->$name) !== $keys) {
        return false;
    }
    if (!$node instanceof Stmt\Catch_ && !$node instanceof Stmt\Case_ && (new Standard())->prettyPrint([$node]) === '') {
        return false;
    }
}

return true;
