<?php

namespace Clean\ReboundNames;

final class Shared
{
    public static ?string $text = null;
}

function leftToTheOther(): string
{
    $found = '';
    $count = 0;
    $items = ['a' => 1, 'b' => 'v'];
    $name = &$items['a'];
    $other = &$name;
    $name = &$count;
    $other = 7;
    if ($items['a'] === 7) {
        $found .= 'bound anew ';
    }
    $name = &$items['b'];
    $second = &$name;
    unset($name);
    $items['b'] = 8;
    if ($second === 8) {
        $found .= 'unset ';
    }

    return $found;
}

function leftByLoops(): string
{
    $found = '';
    $now = '';
    $list = [1, 2];
    foreach ($list as &$item) {
    }
    $last = &$item;
    foreach (['x'] as &$item) {
    }
    $last = 'z';
    if ($list[1] === 'z') {
        $found .= 'foreach ';
    }
    foreach ([1, 2] as $_) {
        $before = &$now;
        $now = &Shared::$text;
    }
    $before = ' 1';
    $now = 'later';
    if ($before === 'later') {
        $found .= 'property ';
    }

    return $found;
}

function leftToAStatic(): string
{
    $kept = 0;
    $other = &$kept;
    $other = 1;
    static $kept;
    $kept = 3;

    return $other === 1 ? 'static' : '';
}
