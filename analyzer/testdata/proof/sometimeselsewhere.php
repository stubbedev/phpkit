<?php

namespace Proof\SometimesElsewhere;

/** @param int|string $key */
function itemWritten(mixed $other, int|string $key, bool $elsewhere): bool
{
    $rows = [];
    $row = &$rows;
    if ($elsewhere) {
        $row = &$other;
    }
    $row[$key] = 1;

    return $rows === [];
}

function wholeWritten(mixed $other, mixed $value, bool $elsewhere): bool
{
    $rows = [];
    $row = &$rows;
    if ($elsewhere) {
        $row = &$other;
    }
    $row = $value;

    return $rows === [];
}

function itemRemoved(mixed $other, bool $elsewhere): bool
{
    $rows = ['a' => 1];
    $row = &$rows;
    if ($elsewhere) {
        $row = &$other;
    }
    unset($row['a']);

    return $rows === ['a' => 1];
}

function changed(mixed &$value): void
{
    $value = [5];
}

function passedOn(mixed $other, bool $elsewhere): bool
{
    $rows = [];
    $row = &$rows;
    if ($elsewhere) {
        $row = &$other;
    }
    changed($row);

    return $rows === [];
}

function stillEmpty(mixed $other, bool $elsewhere): bool
{
    $rows = [];
    $row = &$rows;
    if ($elsewhere) {
        $row = &$other;
    }

    return $rows === [];
}
