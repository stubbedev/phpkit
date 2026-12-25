<?php

namespace ReferencedParameters;

/** @param array<int> $in */
function added(array $in): int
{
    $add = function (array &$to, int $i): void {
        $to[] = $i;
    };
    $add($in, 1);
    $held = [];
    $add($held, 2);

    return \count($in) + \count($held);
}

/** @param \Closure(int, string&): void $fill */
function filled(\Closure $fill): string
{
    $text = 'a';
    $fill(1, $text);

    return $text;
}

function nullable(): string
{
    $fill = function (?string &$out): void {
        $out = 'a';
    };
    $fill($out);

    return $out;
}

function untyped(): string
{
    $fill = function (&$out): void {
        $out = 'a';
    };
    $fill($out);

    return $out;
}
