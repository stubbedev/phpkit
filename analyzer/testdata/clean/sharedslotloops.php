<?php

namespace SharedSlotLoops;

function itemUnderAnyKey(int $key): bool
{
    $items = ['a' => 1, 'k' => 'v'];
    $referred = &$items[$key];
    $found = false;
    foreach ($items as $item) {
        $referred = 1.5;
        if ($item === 1.5) {
            $found = true;
        }
    }
    return $found;
}

function itemGivenByLoop(int $key): bool
{
    $items = ['a' => 1, 'k' => 'v'];
    $referred = &$items[$key];
    $found = false;
    foreach ($items as $item) {
        foreach ([1.5] as $referred) {
        }
        if ($item === 1.5) {
            $found = true;
        }
    }
    return $found;
}
