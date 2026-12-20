<?php

namespace App\Arrays;

/**
 * @param list<string> $list
 */
function takesList(array $list): void
{
}

/**
 * @param non-empty-array<string> $filled
 */
function takesFilled(array $filled): void
{
}

/**
 * @param array{name: string} $shape
 */
function takesShape(array $shape): void
{
}

function takesString(string $text): void
{
}

/**
 * @param array<mixed> $values
 */
function plain(array $values): void
{
    takesList($values);
    takesFilled($values);
    takesShape($values);
    takesString($values);
}

/**
 * @param list<string>|false $chars
 */
function ranges($chars, int $i): string
{
    if ('.' === $chars[$i] && '.' === $chars[$i + 1]) {
        return $chars[$i + 2];
    }
    return '';
}

function lines(string $path): int
{
    $count = 0;
    foreach (preg_split('/\n/', file_get_contents($path)) as $line) {
        $count += strlen($line);
    }
    return $count;
}

function unbuffered(): string
{
    return ob_get_clean();
}
