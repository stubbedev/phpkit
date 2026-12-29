<?php

namespace MovedHoles;

function counted(int $rounds)
{
    $n = 0;
    for ($i = 0; $i < $rounds; $i++) {
        if ($n === 7) {
            $n = false;
        } else {
            $n = $n + 1;
        }
        $step = $n;
    }

    return $n;
}

function jumped(int $rounds)
{
    $n = 0;
    $seen = [];
    for ($i = 0; $i < $rounds; $i++) {
        if ($n === 3) {
            $n = 20;
        }
        if ($n === 25) {
            $n = 5;
        }
        $n++;
        $nine = $n === 9;
        $seen[] = $nine;
    }

    return $seen;
}

function named(int $rounds)
{
    $n = 0;
    for ($i = 0; $i < $rounds; $i++) {
        if ($n === 5) {
            $n = 'x';
        } elseif ($n === 'x') {
            $n = 9;
        } else {
            $n += 2;
        }
        $step = $n;
    }

    return $n;
}
