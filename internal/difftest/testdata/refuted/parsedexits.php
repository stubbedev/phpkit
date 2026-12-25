<?php

use PhpParser\Node\Arg;
use PhpParser\Node\Expr;
use PhpParser\NodeFinder;
use PhpParser\ParserFactory;

$written = ['exit;', 'exit();', 'die;', 'exit(1);', "die('a');", 'exit($a);', 'exit(1,);', 'exit(status: 1);', 'exit(...$a);', 'exit(1, 2);', 'exit(...);'];
$given = [];
foreach ($written as $code) {
    $statements = (new ParserFactory())->createForNewestSupportedVersion()->parse('<?php ' . $code);
    foreach ((new NodeFinder())->findInstanceOf($statements, Expr\Exit_::class) as $exit) {
        $given[] = $exit->expr === null || $exit->expr instanceof Expr;
    }
}
$simple = new \ReflectionMethod(\PhpParser\ParserAbstract::class, 'isSimpleExit');

return count($given) === 7
    && !in_array(false, $given, true)
    && $simple->isPrivate()
    && (string) (new \ReflectionProperty(Arg::class, 'value'))->getType() === Expr::class;
