<?php

namespace App\Benevolentresults;

/** @param resource $h */
function lines($h): string
{
    $display = stream_get_contents($h);
    return str_replace("\r", "\n", $display);
}

/** @param resource $h */
function contents($h): string
{
    return stream_get_contents($h);
}

function guarded(string $path): string
{
    $real = realpath($path);
    if ($real === false) {
        return '';
    }
    return $real;
}

function replaced(string $s): string
{
    return preg_replace('/a/', 'b', $s);
}

function moved(\DateTimeImmutable $at, string $by): \DateTimeImmutable
{
    return $at->modify($by);
}

function movedDays(\DateTimeImmutable $at): \DateTimeImmutable
{
    return $at->modify('+1 day');
}

function lengthOf(\SplFileInfo $file): string
{
    return strtoupper($file->getRealPath());
}

function encoded(mixed $value): string
{
    return json_encode($value);
}

function found(string $s): string
{
    return trim(strstr($s, ':'));
}
