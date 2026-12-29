<?php

namespace MatchesDoubted;

class Reader
{
    /** @param callable(mixed): mixed $callable */
    public function read(callable $callable): int|string
    {
        $read = 1;
        $callable($read);
        return $read;
    }
}

function matched(callable $callable): string
{
    $n = 1;
    $callable($n);
    return match ($n) {
        1 => 'one',
        2 => 'two',
        'text' => 'text',
    };
}

function matchedWithDefault(callable $callable): string
{
    $n = 1;
    $callable($n);
    return match ($n) {
        'text' => 'text',
        default => 'other',
    };
}

function matchedFirst(callable $callable): string
{
    $n = 1;
    $callable($n);
    return match ($n) {
        1 => 'one',
        default => 'other',
    };
}

function matchedTrue(callable $callable): string
{
    $n = 1;
    $callable($n);
    return match (true) {
        is_string($n) => 'text',
        $n === 2 => 'two',
        default => 'other',
    };
}

function matchedAgainst(callable $callable): string
{
    $n = 1;
    $callable($n);
    return match ('text') {
        $n => 'text',
        default => 'other',
    };
}

function matchedCall(callable $callable, Reader $reader): string
{
    return match ($reader->read($callable)) {
        'text' => 'text',
        default => 'other',
    };
}

function switched(callable $callable): string
{
    $n = 1;
    $callable($n);
    switch ($n) {
        case 'text':
            return 'text';
        case 1:
            return 'one';
        default:
            return 'other';
    }
}

function switchedFirst(callable $callable): string
{
    $n = 1;
    $callable($n);
    switch ($n) {
        case 1:
            return 'one';
        case 2:
            return 'two';
    }
    return 'other';
}

function switchedTrue(callable $callable): string
{
    $n = 1;
    $callable($n);
    switch (true) {
        case is_string($n):
            return 'text';
        case $n === 2:
            return 'two';
    }
    return 'other';
}

function switchedCall(callable $callable, Reader $reader): string
{
    switch ($reader->read($callable)) {
        case 'text':
            return 'text';
    }
    return 'other';
}

$writers = [
    static function (mixed &$value): void {
        $value = 'text';
    },
    static function (mixed &$value): void {
        $value = 2;
    },
];
foreach ($writers as $writer) {
    echo matched($writer), ' ', matchedWithDefault($writer), ' ', matchedFirst($writer), ' ', matchedTrue($writer), ' ', matchedAgainst($writer), ' ', matchedCall($writer, new Reader()), "\n";
    echo switched($writer), ' ', switchedFirst($writer), ' ', switchedTrue($writer), ' ', switchedCall($writer, new Reader()), "\n";
}
