<?php

namespace Clean\CapturedReferences;

function readLater(): bool
{
    $rows = ['k' => 1];
    $row = &$rows['k'];
    $read = function () use ($rows): bool {
        return $rows['k'] === 1;
    };
    $row = 5;

    return $read();
}

function readByArrow(): bool
{
    $rows = ['k' => 1];
    $row = &$rows['k'];
    $read = fn (): bool => $rows['k'] === 1;
    $row = 5;

    return $read();
}

function writtenInside(): bool
{
    $rows = ['k' => 1];
    $row = &$rows['k'];
    $write = function () use ($rows): void {
        $rows['k'] = 5;
    };
    $write();

    return $row === 1;
}

function writtenByArrow(): bool
{
    $rows = ['k' => 1];
    $row = &$rows['k'];
    $write = fn (): int => $rows['k'] = 5;
    $write();

    return $row === 1;
}

function readsItemByArrow(): bool
{
    $rows = [1];
    foreach ($rows as &$row) {
        $row = 1;
    }
    $read = fn (): bool => $rows[0] === 1;
    $row = 5;

    return $read();
}

function stillShared(): bool
{
    $rows = ['k' => 1, 'l' => 1];
    $row = &$rows['k'];
    $copy = $rows;
    $copy['l'] = 2;
    unset($row);
    $rows['k'] = 5;

    return $copy['k'] === 1;
}

function stillSharedBack(): bool
{
    $rows = ['k' => 1, 'l' => 1];
    $row = &$rows['k'];
    $copy = $rows;
    $copy['l'] = 2;
    unset($row);
    $copy['k'] = 5;

    return $rows['k'] === 1;
}

function sharedAfterRebinding(): bool
{
    $rows = ['k' => 1, 'l' => 1];
    $row = &$rows['k'];
    $copy = $rows;
    $copy['l'] = 2;
    $other = 3;
    $row = &$other;
    $rows['k'] = 5;

    return $copy['k'] === 1;
}

function sharedAfterLoop(): bool
{
    $rows = [1, 1];
    foreach ($rows as &$row) {
        $row = 1;
    }
    $copy = $rows;
    $copy[0] = 2;
    unset($row);
    $rows[1] = 5;

    return $copy[1] === 1;
}
