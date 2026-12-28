<?php

namespace Undeclared\MadeItems;

function goneOver(int $key)
{
    $seen = [];
    $items = [];
    $item = &$items[$key];
    foreach ($items as $item) {
        $seen[$key] = $item;
    }

    return [$item, $items, $seen];
}

function setToNullAgain(int $key)
{
    $items = [];
    $item = &$items[$key];
    $item = null;

    return [$item, $items];
}

function setPerhapsToNull(int $key, ?string $text)
{
    $items = [1];
    $item = &$items[$key];
    $item = $text;

    return [$item, $items];
}

function setToAnother(int $key)
{
    $items = [];
    $item = &$items[$key];
    $item = 'text';

    return [$item, $items];
}
