<?php

namespace Undeclared\ItemsSet;

function filledUnderTwoKeys($file, $other, array $names)
{
    $seen = [];
    foreach ($names as $name) {
        [$x, $y] = $seen[$file] ??= ['a', 1, ['b' => 'c']];
        [$u, $v] = $seen[$other] ??= ['a', 1, ['b' => 'c']];
        $seen[$file][2][$name] = 'd';
    }
    return $seen;
}

function writtenUnderAnother($file, $other)
{
    $seen = [];
    $seen[$file] = 1;
    $seen[$other] = 'x';
    $got = $seen[$file];
    $set = isset($seen[$file]);
    return [$got, $set];
}

function removedUnderAnother($file, $other)
{
    $seen = [];
    $seen[$file] = 1;
    unset($seen[$other]);
    $got = $seen[$file] ?? null;
    return $got;
}

function writtenUnderReference($file, $other)
{
    $seen = [];
    $key = &$seen[$other];
    $key = $file;
    $seen[$key] = 1;
    $seen[$other] = 'y';
    $got = $seen[$key] ?? null;
    return $got;
}

function writtenUnderItself($file)
{
    $seen = ['a' => 'a'];
    $seen[$file] = 1;
    $seen[$seen['a']] = 'x';
    $got = $seen[$file];
    return $got;
}

function changedKey($file, $other)
{
    $seen = [];
    $seen[$file] = 1;
    $seen[$other] = 'x';
    $file = 'none';
    $got = $seen[$file] ?? null;
    return $got;
}

function sharedItems($file, $other)
{
    $n = 0;
    $seen = [];
    $seen[$file] = &$n;
    $seen[$other] = &$n;
    $seen[$other] = 'x';
    $got = $seen[$file];
    return $got;
}

filledUnderTwoKeys('a', 'a', ['x', 'y']);
filledUnderTwoKeys('a', 'b', ['x', 'y']);
writtenUnderAnother('a', 'a');
writtenUnderAnother('a', 'b');
writtenUnderAnother('1', 1);
removedUnderAnother('a', 'a');
writtenUnderReference('a', 'b');
writtenUnderItself('a');
writtenUnderItself('b');
changedKey('a', 'b');
sharedItems('a', 'b');
sharedItems('a', 'a');
