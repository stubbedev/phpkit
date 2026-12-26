<?php

namespace DestructuredReferences;

function destructured()
{
    $five = [1];
    [&$part] = $five;
    $part = 'x';
    $read = $five;
    $named = ['a' => 1, 'b' => [2]];
    ['a' => &$one, 'b' => [&$two]] = $named;
    $one = 'x';
    $two = 'y';
    $read = $named;
    $rows = [[1], [2]];
    foreach ($rows as [&$cell]) {
        $cell = 'x';
    }
    $read = $rows;
}

function parted()
{
    $rows = [['a' => 1, 'b' => [1.5]], ['a' => 2, 'b' => [2.5]]];
    foreach ($rows as ['a' => &$a, 'b' => [&$b]]) {
        if ($a > 1) {
            $a = 'x';
        }
        $b = null;
    }
    $read = $rows;
    $b = 'last';
    $read = $rows;
    unset($a, $b);
    $empty = [];
    ['a' => &$made, 'k' => &$key] = $empty;
    $read = $empty;
    $made = 1;
    $read = $empty;
    $z = 1;
    $made = &$z;
    $list = ['q'];
    $z = $z;
}

function rebound()
{
    $z = 1;
    $part = &$z;
    $list = ['q', 'r'];
    [&$part] = $list;
    $part = 2;
    $read = $z;
    $read = $list;
}
