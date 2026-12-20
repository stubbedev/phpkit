<?php

namespace Correlation;

function informational(?int $code): int
{
    $info = $code >= 100 && $code < 200;
    if ($info) {
        return $code;
    }
    return 0;
}

function typed(int|string $value): int
{
    $isInt = is_int($value);
    if ($isInt) {
        return $value;
    }
    return strlen($value);
}

/** @param int|array<int>|\Countable $count */
function countable($count): int
{
    if (is_countable($count)) {
        $count = count($count);
    }
    return abs($count);
}

function early(?int $code): int
{
    if ($code >= 1) {
        return $code;
    }
    return 0;
}

/** @param list<string> $lines */
function indented(?string $type, array $lines): string
{
    if (null !== $type) {
        $type = sprintf('[%s] ', $type);
        $indentation = str_repeat(' ', strlen($type));
    }
    $out = '';
    foreach ($lines as $line) {
        if (null !== $type) {
            $out .= $indentation . $line;
        }
    }
    return $out;
}

function wrapped(string $text, int $length, int $width): int
{
    if ($length >= $width) {
        $text = preg_replace_callback('/\s+$/', static fn (array $match): string => '', $text);
        $length = 0;
    }
    if ($length) {
        return count(explode(" ", $text));
    }
    return 0;
}

final class Reference
{
}

/** @param array<string, array> $tags */
function described(bool $lazy, ?string $fallback, array $tags): string
{
    $help = $tags[0]['help'] ?? null;
    if ($lazy) {
        $reference = new Reference();
        $help ??= $fallback;
    } else {
        $reference = null;
    }
    if ($help && $reference) {
        return str_replace('%', '%%', $help);
    }
    return '';
}
