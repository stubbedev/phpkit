<?php

namespace Inspect\UnknownCallees;

final class Held
{
    public int|string $value = 1;
    public static int|string $shared = 1;
    public ?Held $next = null;
}

final class Swaps
{
    public function __construct(mixed &...$given)
    {
        swap(...$given);
    }

    public function run(mixed &...$given): void
    {
        swap(...$given);
    }

    public static function make(mixed &...$given): void
    {
        swap(...$given);
    }
}

function swap(mixed &...$given): void
{
    foreach ($given as &$value) {
        if ($value instanceof Held) {
            $value->value = 'text';
        } else {
            $value = 'text';
        }
    }
}

function byText(string $name, int $n, Held $held): void
{
    if (!is_int($held->value)) {
        return;
    }
    $name($n, $held);
    if (is_string($n) && is_string($held->value)) {
        echo __FUNCTION__, "\n";
    }
}

function byMixed(mixed $any, int $n, Held $held): void
{
    if (!is_int($held->value)) {
        return;
    }
    $any($n, $held);
    if (is_string($n) && is_string($held->value)) {
        echo __FUNCTION__, "\n";
    }
}

function byCallable(callable $callable, int $n, Held $held): void
{
    if (!is_int($held->value)) {
        return;
    }
    $callable($n, $held);
    if (is_string($n) && is_string($held->value)) {
        echo __FUNCTION__, "\n";
    }
}

function byClosure(\Closure $closure, int $n, Held $held): void
{
    if (!is_int($held->value)) {
        return;
    }
    $closure($n, $held);
    if (is_string($n) && is_string($held->value)) {
        echo __FUNCTION__, "\n";
    }
}

/** @param \Closure(int, Held): void $closure */
function bySignature(\Closure $closure, int $n, Held $held): void
{
    if (!is_int($held->value)) {
        return;
    }
    $closure($n, $held);
    if (is_string($n)) {
        echo __FUNCTION__, "\n";
    }
}

function byMethod(object $object, int $n, Held $held): void
{
    if (!is_int($held->value)) {
        return;
    }
    $object->run($n, $held);
    if (is_string($n) && is_string($held->value)) {
        echo __FUNCTION__, "\n";
    }
}

function byStaticMethod(object $like, int $n, Held $held): void
{
    if (!is_int($held->value)) {
        return;
    }
    if (!method_exists($like, 'make')) {
        return;
    }
    $like::make($n, $held);
    if (is_string($n) && is_string($held->value)) {
        echo __FUNCTION__, "\n";
    }
}

function byConstructor(object $like, int $n, Held $held): void
{
    if (!is_int($held->value)) {
        return;
    }
    try {
        new $like($n, $held);
    } catch (\Error) {
        return;
    }
    if (is_string($n) && is_string($held->value)) {
        echo __FUNCTION__, "\n";
    }
}

/** @param array{k: int} $items */
function parts(callable $callable, array $items, int ...$spread): void
{
    if (!is_int(Held::$shared)) {
        return;
    }
    $callable($items['k'], Held::$shared, ...$spread);
    if (is_string($items['k']) && is_string(Held::$shared)) {
        echo __FUNCTION__, "\n";
    }
    foreach ($spread as $n) {
        if (is_string($n)) {
            echo __FUNCTION__, "\n";
        }
    }
}

function decisions(callable $callable, int $n, Held $held, int $by): void
{
    $bound = &$by;
    $callable($n, $held, $by);
    if (is_string($bound)) {
        echo "bound\n";
    }
    if (is_string($n)) {
        echo strtoupper($n), "\n";
    }
    echo match (true) {
        is_string($n) => "match\n",
        default => "other\n",
    };
    $isText = is_string($n);
    if ($isText) {
        echo "kept\n";
    }
    $copy = $n;
    if (is_string($copy)) {
        echo "copy\n";
    }
    switch ($n) {
        case 'text':
            echo "switch\n";
    }
    if (is_int($n)) {
        return;
    }
    echo "reached\n";
    echo $held?->next === null ? "none\n" : "some\n";
    $n = 5;
    if (is_string($n)) {
        echo "never\n";
    }
}

function nulls(callable $callable, int $n, Held $held): void
{
    $callable($n, $held);
    if (!isset($n)) {
        echo "unset\n";
    }
    echo $n ?? "coalesced\n";
    if (empty($held)) {
        echo "empty\n";
    }
    if (!$held) {
        echo "falsy\n";
    }
    if (!$held instanceof Held) {
        echo "no object\n";
    }
}

function created(callable $callable, bool $calls): void
{
    if ($calls) {
        $callable($absent['k'], $other);
    }
    if (isset($absent)) {
        echo "items\n";
    }
    echo $other ?? 'other', "\n";
}

$swap = __NAMESPACE__ . '\swap';
byText($swap, 1, new Held());
byMixed($swap, 1, new Held());
byCallable($swap, 1, new Held());
byClosure(swap(...), 1, new Held());
bySignature(function (int $n, Held $held): void {
}, 1, new Held());
byMethod(new Swaps(), 1, new Held());
byStaticMethod(new Swaps(), 1, new Held());
byConstructor(new Swaps(), 1, new Held());
parts($swap, ['k' => 1], 1, 2);
decisions($swap, 1, new Held(), 1);
nulls(function (mixed &$n, mixed &$held): void {
    $n = $held = null;
}, 1, new Held());
created($swap, true);
created($swap, false);
