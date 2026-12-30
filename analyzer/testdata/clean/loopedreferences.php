<?php

namespace Clean\LoopedReferences;

function writtenThroughCopies(int $number, string $text): string
{
    $written = '';
    $items = [1, 2];
    foreach ([$number, $text] as $given) {
        foreach ([1, 2] as $_) {
            if ($items[1] === 99) {
                $written .= 'written';
            }
            $copy = $items;
            $copy[1] = 99;
        }
        $given = &$items[1];
    }

    return $written;
}
