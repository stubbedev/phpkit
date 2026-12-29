<?php

namespace PositionsFromEnd;

function ofText(string $text): string
{
    $text[-3] = '0';

    return $text;
}

/** @return array{int, string} */
function ofItem(int $number, string $text): array
{
    $items = [$number, $text];
    $items[1][-1] = '0';

    return $items;
}

function atNumber(string $text, int $at): string
{
    $text[$at] = '0';

    return $text;
}

function past(): string
{
    $text = 'abc';
    $text[-4] = '0';

    return $text;
}

function within(): string
{
    $text = 'abc';
    $text[-3] = '0';

    return $text;
}

/** @param non-empty-string $text */
function last(string $text): string
{
    $text[-1] = '0';

    return $text;
}

function longer(string $text): string
{
    $text[5] = '0';

    return $text;
}

/** @param int<0, max> $at */
function fromStart(string $text, int $at): string
{
    $text[$at] = '0';

    return $text;
}

/**
 * @param array<int, string> $items
 * @return array<int, string>
 */
function ofArray(array $items): array
{
    $items[-3] = '0';

    return $items;
}
