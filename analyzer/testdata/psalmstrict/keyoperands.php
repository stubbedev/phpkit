<?php

namespace KeyOperands;

/**
 * @param array<int> $counts
 * @param array<string, int> $named
 * @param list<int> $listed
 */
function keys(array $counts, array $named, array $listed): void
{
    foreach ($counts as $key => $count) {
        echo $key + 1;
        echo $count & $key;
        echo -$key;
        echo $count & ~$key;
        if (is_int($key)) {
            echo $key + 1;
        }
    }
    foreach ($named as $key => $count) {
        echo $key * 2;
    }
    foreach ($listed as $key => $count) {
        echo $key * 2;
    }
}
