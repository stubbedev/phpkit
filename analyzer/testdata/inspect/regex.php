<?php

namespace Inspect;

function regex(string $text): void
{
    if (preg_match('/^(\d+)-(?<word>\w+)?$/', $text, $versioned)) {
        $kept = $versioned;
    }
    $either = $versioned;
    preg_match('/(foo|bar)baz/', $text, $literal);
    if (preg_match('/(a)(b)?c/', $text, $nulls, PREG_UNMATCHED_AS_NULL)) {
        $nullable = $nulls;
    }
    if (preg_match('/(a)(b)?c/', $text, $offsets, PREG_OFFSET_CAPTURE)) {
        $positioned = $offsets;
    }
    if (preg_match_all('/(a)(b)?c/', $text, $all)) {
        $patterns = $all;
    }
    if (preg_match_all('/(a)(b)?c/', $text, $sets, PREG_SET_ORDER)) {
        $ordered = $sets;
    }
    if (preg_match('/(a)|(b)/', $text, $alternatives) === 1) {
        $branches = $alternatives;
    }
    $result = preg_match('/\A(\w+)\z/', $text, $assigned);
    assert($result === 1);
    $word = $assigned[1];
}
