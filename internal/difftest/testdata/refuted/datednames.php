<?php

use Illuminate\Support\Carbon;
use Illuminate\Support\DateFactory;

final class DatedByName
{
    public static function now(): string
    {
        return 'named';
    }
}

$reached = static function (string $class, string $method): mixed {
    $factory = new DateFactory();
    DateFactory::useClass($class);
    try {
        return $factory->$method();
    } catch (Error $error) {
        return $error->getLine();
    } finally {
        DateFactory::useDefault();
    }
};
$source = file((new ReflectionClass(DateFactory::class))->getFileName());
$called = array_search('return $dateClass::$method(...$parameters);', array_map(trim(...), $source), true) + 1;

$unknown = true;
foreach (['', 'no class', 'strlen', '5', 'Illuminate\Support', 'DatedByName::now'] as $text) {
    $unknown = $unknown && !method_exists($text, 'now') && !method_exists($text, 'hasMacro');
}

return $unknown
    && $reached(DatedByName::class, 'now') === 'named'
    && $reached(Carbon::class, 'now') instanceof Carbon
    && is_int($line = $reached('no class', 'now')) && $line > $called;
