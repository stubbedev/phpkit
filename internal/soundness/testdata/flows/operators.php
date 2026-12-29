<?php

namespace App\Operators;

use function App\sink;

function itemOfWritten(): void
{
    $later = ['later'];
    $all = ['sooner'];
    $read = $all[($all = $later) === [] ? 1 : 0];
    sink($read);
}

function joinedToWritten(): void
{
    $later = 'later';
    $text = 'sooner';
    sink($text . ($text = $later));
}

function joinedAtOnce(): void
{
    $later = 'later';
    $text = 'sooner';
    sink($text . '.' . ($text = $later));
}
