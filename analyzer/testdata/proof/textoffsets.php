<?php

namespace TextOffsets;

function unsetInText(string $text): void
{
    $items = ['a' => $text];
    unset($items['a'][1]);
}

function referredTo(string $text): void
{
    $byte = &$text[0];
}

function referredToInArray(string $text): void
{
    $items = [&$text[0]];
}

function given(string $text): void
{
    \preg_match('/a/', 'a', $text[0]);
}

function appendedTo(string $text): void
{
    $text[0] .= 'a';
}

function countedUp(string $text): void
{
    $text[0]++;
}

/** @param array<string>|string $either */
function perhapsText(array|string $either): void
{
    unset($either[0]);
}

function emptyText(): void
{
    $items = ['a' => 'b'];
    $items['a'][0] = '';
}

function noText(string $text): void
{
    $text[] = 'a';
}

function caught(string $text): string
{
    try {
        unset($text[0]);
    } catch (\Error) {
        return 'a';
    }

    return '';
}

/**
 * @param array<int, int> $counts
 * @return array<int, int>
 */
function ofArray(array $counts): array
{
    $counts[0] = 1;
    $counts[0]++;
    $counts[0] += 2;
    unset($counts[1]);
    $first = &$counts[0];
    $first = 3;

    return $counts;
}

function assigned(): string
{
    $text = 'abc';
    $text[0] = 'x';

    return $text;
}

/** @return array<int, string> */
function rewritten(): array
{
    $texts = ['abc', 'b'];
    $texts[0] .= 'x';
    unset($texts[1]);

    return $texts;
}
