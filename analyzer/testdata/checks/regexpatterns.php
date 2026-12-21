<?php

namespace Checks\RegexPatterns;

/**
 * @param '/a/'|'/(/' $either
 * @param array{'/ok/', '~(~'} $list
 */
function patterns(string $s, string $either, array $list, bool $b, \Closure $c): void
{
    preg_match('/ok/', $s);
    preg_match('', $s);
    preg_match('abc', $s);
    preg_match('/abc', $s);
    preg_match('(a(b)', $s);
    preg_match('{a{2}}x', $s);
    preg_match('/a/k', $s);
    preg_match('/a)/', $s);
    preg_match_all('/[a/', $s);
    preg_split('/a**/', $s);
    preg_split('/a{3,1}/', $s);
    preg_grep('/[z-a]/', [$s]);
    preg_match($either, $s);
    preg_match($s, $s);
    preg_match('/' . $s . '(/', $s);
    preg_match('/' . preg_quote($s) . '/', $s);
    preg_match(subject: $s, pattern: '/(/');
    preg_replace($list, '', $s);
    preg_replace(['/a/', '/b/z', $s], '', $s);
    preg_replace_callback(['/*/'], $c, $s);
    preg_filter('/+/', '', $s);
    preg_replace_callback_array(['/a/' => $c, '/(/' => $c], $s);
    preg_replace_callback_array(['/a/' => $c, '/b/' => $c], '/(/');
    preg_match('/(?<!(a{1,2}).{256})/', $s);
    preg_match('/(?<!(a{1,2}).{200})/', $s);
    preg_match('/(?<=a|bc)d\1/', $s);
    preg_match('/(?x) ( # a ) comment
        b ) /', $s);
    preg_quote('/(/');
    preg_match(...);
}
