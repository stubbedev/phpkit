<?php

namespace SwitchesDoubted;

function doubted(callable $callable): string
{
    $n = 1;
    $callable($n);
    switch ($n) {
        case 'text':
            return 'text';
        case 1:
            return 'one';
        case 2:
            return 'two';
    }
    return 'other';
}

function doubtedCase(callable $callable): string
{
    $n = 1;
    $callable($n);
    switch ('text') {
        case $n:
            return 'text';
    }
    return 'other';
}

function known(): string
{
    $n = 1;
    switch ($n) {
        case 'text':
            return 'text';
    }
    return 'other';
}

function matchedKnown(): string
{
    $n = 1;
    return match ($n) {
        'text' => 'text',
        default => 'other',
    };
}

$write = static function (mixed &$value): void {
    $value = 'text';
};
echo doubted($write), ' ', doubtedCase($write), ' ', known(), ' ', matchedKnown(), "\n";
