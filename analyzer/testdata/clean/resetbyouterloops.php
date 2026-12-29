<?php

declare(strict_types=1);

namespace Clean\ResetByOuterLoops;

final class Part
{
    public string $name = 'part';
}

function lastIsReset(int $rounds): string
{
    $part = new Part();
    for ($round = 0; $round < $rounds; $round++) {
        for ($step = 0; $step < 2; $step++) {
            if ($round === 2) {
                echo $part->name;
                continue;
            }
            $part = $step;
        }
        $part = new Part();
    }

    return $part->name;
}

function thrownBeforeItChanges(int $rounds): string
{
    $part = new Part();
    try {
        for ($round = 0; $round < $rounds; $round++) {
            for ($step = 0; $step < 2; $step++) {
                if ($round === 2) {
                    throw new \RuntimeException($part->name);
                }
                $part = $step;
            }
            $part = new Part();
        }
    } catch (\RuntimeException) {
        return $part->name;
    }

    return $part->name;
}
