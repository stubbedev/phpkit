<?php

namespace Issues\CheckedSides;

/**
 * @param list<'a'> $letters
 */
function sides(bool $flag, int $number, array $letters): void
{
    if ($flag && is_string($number)) {
        echo 'never';
    }
    if ($flag && in_array('c', $letters, true)) {
        echo 'never';
    }
    if (is_string($number) || $flag) {
        echo 'maybe';
    }
}
