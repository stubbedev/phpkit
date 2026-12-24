<?php

namespace StringConversions;

enum Suit: string
{
    case Hearts = 'h';
}

class Plain
{
}

class Texted
{
    public function __toString(): string
    {
        return '';
    }
}

function objects(Plain $plain, Suit $suit, object $any, \Closure $closure, ?Plain $nullable): void
{
    $casts = [(string) $plain, (string) $suit, (string) Suit::Hearts, (string) $any, (string) $closure, (string) $nullable];
    echo $plain, $suit;
    print $plain;
    echo "a $plain", "$suit", "{$nullable}";
}

/** @param array<int> $list */
function arrays(array $list): void
{
    $casts = [(string) $list, (string) [], (string) [1]];
    echo $list;
    print [1];
    echo "a $list";
}

/**
 * @param array<int>|Plain $either
 * @param array<int>|string $text
 * @param Plain|string $object
 * @param array<int>|Texted $texted
 */
function unions(array|Plain $either, array|string $text, Plain|string $object, array|Texted $texted): void
{
    $casts = [(string) $either, (string) $text, (string) $object, (string) $texted];
    echo "$either", "$text", "$object", "$texted";
}

/**
 * @param Plain&\Stringable $stringable
 * @param object{a: int}&Texted $shape
 */
function converted(Texted $texted, \Stringable $any, $stringable, $shape, Suit $suit, ?int $number): void
{
    $casts = [(string) $texted, (string) $any, (string) $stringable, (string) $shape, $suit->value, (string) $number];
    echo $texted, "a $any";
}
