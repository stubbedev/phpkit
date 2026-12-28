<?php

namespace Undeclared\OverlaidLoops;

function sameItem(string $key, bool $value)
{
    $fields = ['a' => 1, 'k' => 'v'];
    $items = [];
    $items['s' . $key] = $value;
    foreach ($items as $item) {
        foreach ($fields as $item) {
            $key = $item;
        }
    }

    return [$items, $item, $key];
}

function sameKey(string $name, bool $value)
{
    $fields = ['a' => 1, 'k' => 'v'];
    $items = [];
    $items['s' . $name] = $value;
    foreach ($items as $key => $item) {
        foreach ($fields as $key => $field) {
            $name = $field;
        }
        $items[$key] = $item ? 1.5 : 2;
    }

    return [$items, $key, $name];
}

function eachItsOwn(string $name, bool $value)
{
    $fields = ['a' => 1, 'k' => 'v'];
    $items = [];
    $items['s' . $name] = $value;
    foreach ($items as $key => $item) {
        foreach ($fields as $field) {
            $name = $field;
        }
        $items[$key] = 1.5;
    }

    return [$items, $key, $name];
}
