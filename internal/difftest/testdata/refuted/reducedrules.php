<?php

$parser = (new PhpParser\ParserFactory())->createForHostVersion();
$callbacks = new ReflectionProperty(PhpParser\ParserAbstract::class, 'reduceCallbacks');
$withoutCallback = array_filter($callbacks->getValue($parser), is_null(...));
$reduced = [];
$recording = [];
foreach (array_keys($withoutCallback) as $rule) {
    $recording[$rule] = static function () use ($rule, &$reduced): void {
        $reduced[] = $rule;
    };
}
$callbacks->setValue($parser, $recording + $callbacks->getValue($parser));
$parser->parse('<?php echo 1;');

return $reduced !== [];
