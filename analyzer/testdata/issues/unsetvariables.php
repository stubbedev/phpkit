<?php

namespace UnsetVariables;

function never(): string
{
    if (isset($year) || isset($all)) {
        return isset($year) ? $year : 'all';
    }
    return '';
}

function sometimes(int $n): string
{
    if ($n > 1) {
        $year = 'many';
    }
    if (isset($year)) {
        return $year;
    }
    return '';
}
