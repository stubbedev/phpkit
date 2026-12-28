<?php

namespace GivenItems;

function show(bool $same): void
{
    echo $same ? 'same ' : 'other ';
}

/** @param array<int, mixed> $items */
function writeFirst(array $items): int
{
    $items[0] = 'text';
    return 1;
}

function byTernary(int $n): void
{
    $v = 1;
    $b = [&$v];
    $x = $n > 0 ? $b : [];
    $q = &$x[0];
    $q = 'text';
    show($v === 1);
}

function besideValues(int $n): void
{
    $v = 1;
    $b = [&$v];
    $x = $n > 0 ? $b : [];
    $y = array_values([5 => $b]);
    $q = &$x[0];
    $q = 'text';
    show($y[0][0] === 1);
}

function besideMerged(int $n): void
{
    $v = 1;
    $b = [&$v];
    $x = $n > 0 ? $b : [];
    $y = array_merge([$b], []);
    $q = &$x[0];
    $q = 'text';
    show($y[0][0] === 1);
}

/** @param array<int, mixed>|null $given */
function byCoalescing(?array $given): void
{
    $v = 1;
    $b = [&$v];
    $x = $given ?? $b;
    $x[0] = 'text';
    show($v === 1);
}

function byMatch(int $n): void
{
    $v = 1;
    $b = [&$v];
    $x = match ($n) {
        1 => $b,
        default => [],
    };
    $x[0] = 'text';
    show($v === 1);
}

function bySpread(): void
{
    $v = 1;
    $b = [&$v];
    $x = [...$b];
    $x[0] = 'text';
    show($v === 1);
}

function byReversal(): void
{
    $v = 1;
    $b = [&$v];
    $x = array_reverse($b);
    $x[0] = 'text';
    show($v === 1);
}

function toItself(): void
{
    $v = 1;
    $b = [&$v];
    $b = array_reverse($b);
    $b[0] = 'text';
    show($v === 1);
}

function wrapped(): void
{
    $v = 1;
    $b = [&$v];
    $b = [$b];
    $b[0][0] = 'text';
    show($v === 1);
}

function added(): void
{
    $v = 1;
    $b = [&$v];
    $x = [];
    $x += $b;
    $x[0] = 'text';
    show($v === 1);
}

function destructured(): void
{
    $v = 1;
    $b = [&$v];
    [$x] = [$b];
    $x[0] = 'text';
    show($v === 1);
}

function iterated(): void
{
    $v = 1;
    $rows = [[&$v]];
    foreach ($rows as $row) {
        $row[0] = 'text';
    }
    show($v === 1);
}

function leftShared(): void
{
    $v = 1;
    $b = [&$v];
    $x = array_slice($b, 0, 1);
    unset($v);
    $x[0] = 'text';
    show($b[0] === 1);
}

function passed(): void
{
    $v = 1;
    $b = [&$v];
    writeFirst($b);
    show($v === 1);
}

function calledLater(): void
{
    $v = 1;
    $b = [&$v];
    $later = function () use ($b): array {
        return $b;
    };
    $v = 'text';
    show($later()[0] === 1);
}

function calledLaterByArrow(): void
{
    $v = 1;
    $b = [&$v];
    $later = fn (): array => $b;
    $v = 'text';
    show($later()[0] === 1);
}

function writtenByCallbacks(): void
{
    $v = 1;
    $b = [&$v];
    array_map(function (int $n) use ($b): int {
        $copy = $b;
        $copy[0] = $n;
        return $n;
    }, [5]);
    show($v === 5);
    array_map(function (int $n) use ($b): int {
        $q = &$b[0];
        $q = $n;
        return $n;
    }, [6]);
    show($v === 6);
    array_map(function (array $items): int {
        $items[0] = 7;
        return 1;
    }, [$b]);
    show($v === 7);
    array_map(writeFirst(...), [$b]);
    show($v === 7);
}

function takenByReference(): void
{
    $v = 1;
    $b = [&$v];
    @array_map(function (int &$item): void {
        $item = 5;
    }, $b);
    show($v === 1);
}

function writtenByBuiltin(): void
{
    $v = 1;
    $b = [&$v];
    array_map(function (string $text) use ($b): int {
        return (int) preg_match('/a/', $text, $b[0]);
    }, ['a']);
    show($v === 1);
}

function itemsRead(): void
{
    $v = 1;
    $b = [&$v];
    $texts = array_map(strval(...), $b);
    $sums = array_map(function (int $item): int {
        $item++;
        return $item;
    }, $b);
    show($v === 1);
}

function onlyCounted(): void
{
    $v = 1;
    $b = [&$v];
    $n = count($b);
    $n = 'text';
    $keys = array_keys($b);
    $keys[0] = 'text';
    $lengths = array_map(fn (int $item): int => $item + 1, $b);
    $lengths[0] = 'text';
    show($v === 1);
}

byTernary(1);
besideValues(1);
besideMerged(1);
byCoalescing(null);
byMatch(1);
bySpread();
byReversal();
toItself();
wrapped();
added();
destructured();
iterated();
leftShared();
passed();
calledLater();
calledLaterByArrow();
writtenByCallbacks();
takenByReference();
writtenByBuiltin();
itemsRead();
onlyCounted();
