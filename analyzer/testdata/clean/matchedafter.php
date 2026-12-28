<?php

namespace App\MatchedAfter;

/** @throws \UnhandledMatchError */
function letter(string $grade): string
{
    $points = match ($grade) {
        'a' => 3,
        'b', 'c' => 2,
    };

    return listed($grade) . $points;
}

/** @param 'a'|'b'|'c' $grade */
function listed(string $grade): string
{
    return $grade;
}

/** @throws \UnhandledMatchError */
function sized(int|string|null $value): int
{
    $size = match (true) {
        is_int($value) => 1,
        is_string($value) => 2,
    };

    return is_int($value) ? $size : strlen($value);
}

function caught(string $grade): string
{
    try {
        $points = match ($grade) {
            'a' => 3,
            'b' => 2,
        };
    } catch (\UnhandledMatchError) {
        return $grade === 'a' || $grade === 'z' ? '' : $grade;
    }

    return $grade === 'a' ? (string) $points : '';
}

function lastly(string $grade): string
{
    $left = '';
    try {
        $left = match ($grade) {
            'a' => 'x',
            'b' => 'y',
        };
    } catch (\Error) {
        $left = 'none';
    } finally {
        if ($grade !== 'a' && $grade !== 'b') {
            $left .= $grade;
        }
    }

    return $left;
}

function defaulted(string $grade): bool
{
    $points = match ($grade) {
        'a' => 3,
        default => 0,
    };

    return $points === 0 && $grade === 'b';
}

/** @throws \UnhandledMatchError */
function setWithin(string $grade): string
{
    match ($grade) {
        'a' => $out = 'x',
        'b' => $out = 'y',
    };

    return $out;
}

/** @throws \UnhandledMatchError */
function repeated(string ...$grades): string
{
    $out = '';
    foreach ($grades as $grade) {
        if ($out !== '' && $grade === 'z') {
            break;
        }
        $out .= match ($grade) {
            'a' => 1,
            'b' => 2,
        };
    }

    return $out;
}

abstract class Pages
{
    abstract public function current(): int;

    /** @return int<1, max>|null */
    public function previous(): ?int
    {
        return $this->current() > 1 ? $this->current() - 1 : null;
    }
}
