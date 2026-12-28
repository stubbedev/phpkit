<?php

namespace ExponentialPatterns;

const WORDS = '/^(\w+\s?)*$/';

function isName(string $name): bool
{
    return preg_match('/^([a-z0-9]+([._][a-z0-9])* ?)+$/', $name) === 1;
}

function isSafe(string $input): bool
{
    return !preg_match(WORDS, $input);
}

function cleaned(string $text): ?string
{
    return preg_replace(['/\s+/', '~^(?:/?[^/]+)+/?$~'], '', $text);
}

function called(string $text): ?string
{
    return preg_replace_callback_array(['/^(a|a)*$/' => static fn(array $m): string => $m[0]], $text);
}

function eitherPattern(string $text, bool $strict): array|false
{
    return preg_split($strict ? '/^(["$]+,?)+$/' : '/,/', $text);
}

function words(string $text): bool
{
    return preg_match('/^\w+(?:\s\w+)*$/', $text) === 1;
}

function possessive(string $text): bool
{
    return preg_match('/^(\w++\s?)*$/', $text) === 1;
}

function atomic(string $text): bool
{
    return preg_match('/^(?>(?:\w+\s?)*)$/', $text) === 1;
}

function trimmed(string $text): ?string
{
    return preg_replace('/^\s+|\s+$/', '', $text);
}

function quotedText(string $text): bool
{
    return preg_match('/^"(?:[^"\\\\]|\\\\.)*"$/s', $text) === 1;
}

function path(string $text): bool
{
    return preg_match('~^(?:/[^/]+)+/?$~', $text) === 1;
}

function alwaysMatches(string $text): bool
{
    return preg_match('/(\w+)+/', $text) === 1;
}

function built(string $text, string $part): bool
{
    return preg_match('/^(' . $part . '+)+$/', $text) === 1;
}

function quoted(string $text): string
{
    return preg_quote('/^(a+)+$/') . $text;
}

function invalid(string $text): bool
{
    return preg_match('/^((a+)+$/', $text) === 1;
}
