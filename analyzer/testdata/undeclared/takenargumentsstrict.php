<?php

declare(strict_types=1);

namespace Undeclared\TakenArguments\Strict;

function takesWhole(int $whole) {}

function takesFraction(float $fraction) {}

function kinds($whole, $fraction, $text)
{
    takesWhole($whole);
    $shownWhole = $whole;
    takesFraction($fraction);
    $shownFraction = $fraction;
    trim($text);
    $shownText = $text;
}

kinds(1, 2, 'text');
kinds(1, 2.5, '5');
