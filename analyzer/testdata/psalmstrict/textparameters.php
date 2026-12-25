<?php

namespace TextParameters;

final class Written extends \Exception {}

/** @param array<string> $lines */
function checked(string $text, array $lines): void
{
    echo ctype_digit($text) ? 'a' : 'b';
    file_put_contents('a', $text);
    file_put_contents('a', $lines);
    file_put_contents('a', \STDIN);
}

function wider(mixed $any, int $number, ?string $maybe, bool $flag, array $list, object $object): void
{
    echo ctype_digit($any) ? 'a' : 'b';
    echo ctype_digit($number) ? 'a' : 'b';
    echo ctype_digit($maybe) ? 'a' : 'b';
    echo ctype_alpha($flag) ? 'a' : 'b';
    echo ctype_xdigit($list) ? 'a' : 'b';
    file_put_contents('a', $any);
    file_put_contents('a', $number);
    file_put_contents('a', $maybe);
    file_put_contents('a', $list);
    file_put_contents('a', $object);
    file_put_contents('a', new Written());
}
