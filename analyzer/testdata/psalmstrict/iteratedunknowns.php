<?php

namespace IteratedUnknowns;

/** @param Missing|array<int, int> $besideArray */
function loops(Missing $items, $besideArray): void
{
    foreach ($items as $_item) {
        echo 'item';
    }
    foreach ($besideArray as $_item) {
        echo 'item';
    }
    foreach (clone $items as $_item) {
        echo 'item';
    }
}
