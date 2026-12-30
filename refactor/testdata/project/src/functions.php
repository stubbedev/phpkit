<?php

declare(strict_types=1);

namespace App;

use App\Models\User;

/**
 * @param list<int> $numbers
 */
function average(array $numbers): float
{
    $sum = 0;
    foreach ($numbers as $number) {
        $sum += $number;
    }
    $count = count($numbers);

    return $sum / max($count, 1);
}

function upper(string $text): string
{
    return strtoupper($text) . '!';
}

function shout(string $text): string
{
    return upper($text) . upper('so');
}

/**
 * @param int $number
 * @return int
 */
function twice($number)
{
    return $number * 2;
}

function named(User $user): string
{
    $name = $user->label();

    return $name;
}
