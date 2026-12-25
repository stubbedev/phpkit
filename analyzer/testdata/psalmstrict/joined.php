<?php

function one(string $l): string
{
    $line = preg_replace('~a~', '', $l);
    if (str_starts_with($line, '#')) {
        $line = '\\' . $line;
    }

    return 'a' . $line;
}

function two(string $l): string
{
    $line = preg_replace('~a~', '', $l);
    if (str_starts_with($line, '#') || str_starts_with($line, 'b')) {
        return '\\' . $line;
    }

    return 'a' . $line;
}

function three(string $l): string
{
    $line = preg_replace('~a~', '', $l);
    if ($n = str_starts_with($line, '!')) {
        $line = substr($line, 1);
    }
    if ('' === $line) {
        return '';
    }
    if (str_starts_with($line, '#') || str_starts_with($line, 'b')) {
        return '\\' . $line;
    }

    return 'a' . $line . (string) $n;
}

function four(string $l): string
{
    $line = preg_replace('~a~', '', $l);
    if (str_contains($line, '#')) {
        return '\\' . $line;
    }

    return ltrim($line) . $line;
}

function five(?string $line): string
{
    if (strlen($line) > 3) {
        return $line . 'a';
    }

    return ltrim($line) . $line;
}

function takes(string $text): void
{
    echo $text;
}

/** @param list<mixed> $given */
function six(array $given, ?string $other, ?string $named): string
{
    if ($named !== null) {
        return $named . 'a';
    }
    foreach ($given as $one) {
        takes($one);
        if ($one === $other) {
            return sprintf('%s', $one);
        }
    }
    foreach ($given as $one) {
        if ($one === $other) {
            return sprintf('%s', $one);
        }
    }
    needsText($other);

    return $other . 'b';
}

function needsText(?string $text): void
{
    echo $text ?? '';
}
