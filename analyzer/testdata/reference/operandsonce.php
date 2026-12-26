<?php

namespace OperandsOnce;

function told(object $given): void
{
}

/** @param array{k: int, n: int}|array{k: null, n: string} $row */
function neverMetAmongAlternatives(array $row, int $x): void
{
    if ($x === 1 || (is_int($row['k']) && is_string($row['n']) && $x === 2) || $x === 3) {
        told([$x]);
    }
}

/** @param array{k: int, n: int}|array{k: null, n: string} $row */
function neverMetAtTheEnd(array $row, int $x): void
{
    if ($x === 1 || $x === 3 || (is_int($row['k']) && is_string($row['n']) && $x === 2)) {
        told([$x]);
    }
}

/** @param array{k: int, n: int}|array{k: null, n: string} $row */
function alwaysMetAmongConditions(array $row, int $x): void
{
    if ($x !== 1 && (!is_int($row['k']) || !is_string($row['n']) || $x !== 2) && $x !== 3) {
        return;
    }
    told([$x]);
}

/** @param array{k: int, n: int}|array{k: null, n: string} $row */
function metAmongAlternatives(array $row, int $x): void
{
    if ($x === 1 || (is_int($row['k']) && is_int($row['n']) && $x === 2) || $x === 3) {
        told([$x]);
    }
}
