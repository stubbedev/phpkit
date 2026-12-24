<?php

namespace Closurewrites;

function compiled(string $regex): bool
{
    $state = (object) ['vars' => [], 'other' => 1];
    $getVars = static function (array $m) use ($state): string {
        $state->vars[] = $m[1];

        return '';
    };
    $state->vars = [];
    $state->other = 2;
    preg_replace_callback('#<(\w+)>#', $getVars, $regex);
    if ($state->other === 2) {
        echo 'kept';
    }
    if ($state->vars) {
        return true;
    }

    return false;
}

function compiledThroughProperty(string $regex): bool
{
    $state = (object) ['vars' => []];
    $state->getVars = static function (array $m) use ($state): string {
        $state->vars[] = $m[1];

        return '';
    };
    $state->vars = [];
    preg_replace_callback('#<(\w+)>#', $state->getVars, $regex);
    if ($state->vars) {
        return true;
    }

    return false;
}

final class Counter
{
    public int $count = 0;
    public bool $done = false;
}

/** @param list<int> $items */
function counted(array $items): string
{
    $c = new Counter();
    $c->count = 0;
    $c->done = false;
    array_walk($items, function (int $i) use ($c): void {
        $c->count++;
        $c->done = true;
    });
    if ($c->count === 0) {
        return 'none';
    }
    return $c->done ? 'done' : 'open';
}

/** @param list<int> $items */
function arrow(array $items): bool
{
    $c = new Counter();
    $c->count = 0;
    array_map(fn(int $i): int => $c->count += $i, $items);
    return $c->count === 0;
}

function direct(): bool
{
    $c = new Counter();
    $c->done = false;
    $f = function () use ($c): void {
        $c->done = true;
    };
    $f();
    return $c->done === false;
}

/** @param list<int> $items */
function stillKnown(array $items): bool
{
    $c = new Counter();
    $c->done = false;
    array_map(fn(int $i): int => $i + 1, $items);
    return $c->done === false;
}

/** @param list<int> $items */
function readOnly(array $items): bool
{
    $c = new Counter();
    $c->done = false;
    array_map(fn(int $i): int => $i + $c->count, $items);
    return $c->done === false;
}

$total = new Counter();
$total->done = false;
array_map(function (int $i) use ($total): void {
    $total->done = true;
}, [1]);
if ($total->done) {
    echo 'done';
}

/** @param list<int> $items */
function dynamicName(array $items, string $name): bool
{
    $c = new Counter();
    $c->done = false;
    array_map(function (int $i) use ($c, $name): void {
        $c->$name = true;
    }, $items);
    return $c->done === false;
}

/** @param list<int> $items */
function ownParameter(array $items): bool
{
    $c = new Counter();
    $c->done = false;
    array_map(fn(Counter $c): bool => $c->done = true, [new Counter()]);
    return $c->done === false;
}
