<?php

namespace Inspect\StringCast;

/**
 * @param int<0, max> $natural
 * @param 5|7 $picked
 * @param non-empty-string $filled
 */
function casts(int $number, int $natural, int $picked, float $ratio, bool $flag, ?string $maybe, string $filled, int|bool $either, \Stringable $object): void
{
    $a = (string) $number;
    $b = (string) $natural;
    $c = (string) $picked;
    $d = (string) $ratio;
    $e = (string) $flag;
    $f = (string) $maybe;
    $g = (string) $filled;
    $h = (string) $either;
    $i = (string) $object;
    $j = (string) 1.5;
    $k = (string) 1e25;
    $l = (string) null;
    $m = strval($number);
    $n = 'a' . 0.1;
}

/** @param int<1, 3> $small */
function interpolations(int $number, int $small, string $text, bool $flag, \Stringable $object): void
{
    $a = "a{$number}b";
    $b = "a{$small}b";
    $c = "$text";
    $d = "x$text";
    $e = "{$flag}";
    $f = "<$object>";
    $g = "\t$number\n";
    $h = "cost $5 $number";
    $i = "$number$number";
    $j = `ls $text`;
}

class Texted
{
    /** @return non-empty-string */
    public function __toString(): string
    {
        return 'x';
    }
}

/**
 * @template T of Texted
 * @param class-string<Texted> $name
 * @param class-string<Texted>|Texted $either
 * @param class-string<T> $templated
 * @param Texted&\Countable $both
 */
function classNames(string $name, string|Texted $either, string $templated, $both): void
{
    $a = (string) $name;
    $b = (string) $either;
    $c = (string) $templated;
    $d = (string) $both;
    $e = new $a();
}
