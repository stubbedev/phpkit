<?php

function heldReferences(string $key): array
{
    $first = 1;
    $literal = ['a' => [&$first, 2]];
    $first = 's';
    $row = $literal['a'];
    $first = 5;
    $second = 1;
    $listed = [&$second];
    $listed[0] = 'back';
    $third = 1;
    $fourth = 2;
    $rebound = [];
    $rebound['q'] = &$third;
    $rebound['q'] = &$fourth;
    $third = 'no';
    $appended = [];
    $appended[] = &$fourth;
    $fourth = 'ap';

    return [$literal, $row, $second, $rebound, $appended];
}

function movedReferences(string $key): array
{
    $copied = ['a' => 1];
    $item = &$copied['a'];
    $copy = $copied;
    $item = 2;
    $replaced = ['a' => ['b' => 1]];
    $inner = &$replaced['a']['b'];
    $replaced['a'] = ['b' => 2];
    $sorted = [3, 1];
    $moved = &$sorted[0];
    sort($sorted);
    $moved = 'x';
    $thinned = ['a' => 1, 'k' => 2];
    $left = &$thinned['a'];
    unset($thinned[$key]);
    $left = 'x';

    return [$copy, $inner, $sorted, $thinned];
}

function sharedCells(Slots $slots, bool $flag): array
{
    $slots->value = 1;
    $row = ['p' => 0];
    $row['p'] = &$slots->value;
    $slots->value = 8;
    $read = $row;
    if ($flag) {
        $row['p'] = 'w';
    }
    $rows = ['k' => 1];
    $pair = [&$rows['k'], &$rows['n']];
    $pair[0] = 'first';

    return [$slots->value, $read, $rows, $pair];
}
