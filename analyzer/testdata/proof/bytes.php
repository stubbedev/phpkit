<?php

namespace Bytes;

/** @param non-empty-string $some */
function stored(string $text, string $any, string $some): string
{
    $text[0] = 'a';
    $text[1] = $any;
    $text[2] = $some;
    $text[3] = 'ab';
    $text[4] = 5;

    return $text;
}

function scanned(string $text, string $format): void
{
    sscanf($text, '%d', $number);
    sscanf($text, $format, $number);
}

final class Named
{
    public function assigned(bool $own, string $name): void
    {
        $known = $own ? 'first' : 'second';
        $$known = 1;
        $either = $own ? 'this' : 'second';
        $$either = 1;
        $$name = 1;
    }
}
