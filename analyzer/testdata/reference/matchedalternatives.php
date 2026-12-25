<?php

namespace Matchedalternatives;

use function PHPStan\dumpType;

function optionalInBranch(string $text): void
{
    if (preg_match('/(k)(:)?|(t)|(\d)/', $text, $found)) {
        dumpType($found);
        if ($found[1] !== '') {
            return;
        }
        if (isset($found[3]) && $found[3] !== '') {
            return;
        }
        echo $found[4];
    }
    if (preg_match('/(a)?(b)|(c)/', $text, $found)) {
        dumpType($found);
        echo $found[2];
    }
    if (preg_match('/(a)|((b)|(c))/', $text, $found)) {
        dumpType($found);
        echo $found[3];
    }
}

function repeatedAlternation(string $text): void
{
    if (preg_match('/(?:(a)|(b))+/', $text, $found)) {
        dumpType($found);
        echo $found[2];
    }
}

function unmatchedAsNull(string $text): void
{
    if (preg_match('/(a)|(b)|(c)/', $text, $found, PREG_UNMATCHED_AS_NULL)) {
        dumpType($found);
    }
    if (preg_match('/(a)(z)?|(b)/', $text, $found, PREG_UNMATCHED_AS_NULL)) {
        dumpType($found);
    }
}
