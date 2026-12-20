<?php

namespace App\RangeKeys;

function read(): void
{
    $r = range(1, 100);
    echo $r[99];
    echo $r[100];
    echo $r[-1];
    echo $r[150] ?? 0;
    echo $r[50] ?? 0;
}

function appended(): void
{
    $r = range(1, 100);
    $r[] = 5;
    echo $r[100];
}

function looped(): void
{
    $r = range(1, 100);
    while (rand(0, 1) === 1) {
        $r[] = 1;
    }
    echo $r[200];
}

function merged(bool $c): void
{
    $r = $c ? range(1, 100) : range(1, 200);
    echo $r[150];
    echo $r[250];
    $s = $c ? range(1, 100) : [1, 2];
    echo $s[150];
}

function stepped(): void
{
    $r = range(5, 1000, 5);
    echo $r[199];
    echo $r[200];
    $f = range(1.0, 100.0);
    echo $f[200];
    $n = range(-5, 1000);
    echo $n[1005];
    echo $n[1006];
}

function derived(): void
{
    $sliced = array_slice(range(1, 100), 0, 10);
    echo $sliced[100];
    $sorted = range(1, 100);
    sort($sorted);
    echo $sorted[100];
    $pushed = range(1, 100);
    array_push($pushed, 1);
    echo $pushed[100];
    $assigned = range(1, 100);
    $assigned[100] = 1;
    echo $assigned[100];
    $filtered = array_filter(range(0, 100));
    echo $filtered[100];
    $unset = range(1, 100);
    unset($unset[5]);
    echo $unset[99];
}

/** @param list<int> $p */
function takesList(array $p): void
{
}

/** @param array<int<0, 200>, int> $p */
function takesKeys(array $p): void
{
}

function passed(): void
{
    takesList(range(1, 100));
    takesKeys(range(1, 100));
}

function keys(): void
{
    $r = range(1, 100);
    foreach ($r as $k => $v) {
        if ($k < 100) {
            echo $v;
        }
    }
    $last = array_key_last($r);
    if ($last > 99) {
        echo 'never';
    }
}
