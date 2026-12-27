<?php

namespace Undeclared\UnknownCallees;

final class Held
{
    public int|string $value = 1;
    public static int|string $shared = 1;
}

/**
 * @param array{k: int} $items
 * @param \Closure(int): void $stated
 */
function passed(callable $callable, \Closure $stated, array $items, int $n, int $kept, Held $held, int ...$spread): void
{
    if (!is_int($held->value) || !is_int(Held::$shared)) {
        return;
    }
    $stated($kept);
    $callable($n, $held, $items['k'], Held::$shared, ...$spread);
    $number = $kept;
    $written = $n;
    $given = $held;
    $item = $items['k'];
    $shared = Held::$shared;
    $unpacked = $spread;
    if (is_string($written) && is_string($item) && is_string($shared) && is_string($unpacked[0])) {
        echo gettype($number), $written, get_debug_type($given), $item, $shared, $unpacked[0], "\n";
    }
}

function maybeCreated(callable $callable): void
{
    $items = [];
    $callable($items['k'], $absent['k']);
    $left = $items;
    if ($left === []) {
        echo "none\n";
    }
    if (isset($left['k'])) {
        echo "created\n";
    }
    if (isset($absent)) {
        echo "absent created\n";
    }
}

function onUnknownObject(callable $callable, object $object): void
{
    $callable($object->items[0]);
    $left = $object->items;
    echo gettype($left), "\n";
}

function returned(callable $callable)
{
    $value = 1;
    $callable($value);

    return $value;
}

function counted(callable $callable): void
{
    $count = 0;
    $callable($count);
    if ($count < 0) {
        $below = $count;
        echo $below, "\n";
    }
    for ($i = 0; $i < 3; $i++) {
        if ($count < $i) {
            $count++;
            $stepped = $count;
            echo $stepped, "\n";
        }
    }
    $callable($count);
    if ($count < 0) {
        $left = $count;
        echo $left, "\n";
    }
}

/** @param array<int, \Closure> $calls */
function underAnyKey(callable $callable, array $calls, int $key): bool
{
    $callable($key);

    return $calls[$key] !== null;
}

counted(function (mixed &$count): void {
    $count = -2;
});
$result = returned(function (mixed &$given): void {
    $given = 'text';
});
echo gettype($result), "\n";
onUnknownObject(fn (mixed ...$given): int => count($given), (object) ['items' => 'text']);
maybeCreated(fn (mixed ...$given): int => count($given));
maybeCreated(function (mixed &...$given): void {
    $given = [];
});
maybeCreated(function (mixed &$first, mixed &$second): void {
    $first = 'text';
});
passed(function (mixed &...$given): void {
    foreach ($given as &$value) {
        $value = 'text';
    }
}, function (int $n): void {
}, ['k' => 1], 1, 1, new Held(), 1);
