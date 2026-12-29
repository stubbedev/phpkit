<?php

namespace Undeclared\FailingBuiltins;

function lines($n) { return str_repeat('-', $n); }
function apart($by) { return intdiv(10, $by); }
function part($by) { return 10 / $by; }
function rest($by) { return 10 % $by; }
function shifted($by) { return 1 << $by; }
function split($text, $by) { return explode($by, $text); }
function chunked(int $size) { return array_chunk([1, 2], $size); }
function pads($text) { return str_pad('abc', 2, $text); }
function decoded(string $text, int $depth) { return json_decode($text, true, $depth); }
function based(string $text, int $from) { return base_convert($text, $from, 10); }
function compared($n) { return strncmp('a', 'b', $n); }
function words(string $text, int $format) { return str_word_count($text, $format); }
function counted($mode) { return count([1], $mode); }
function any($list) { return array_rand($list); }

$failing = [
    static fn () => lines(-1),
    static fn () => apart(0),
    static fn () => part(0),
    static fn () => part(0.0),
    static fn () => rest(0),
    static fn () => shifted(-1),
    static fn () => split('a', ''),
    static fn () => chunked(0),
    static fn () => based('1', 1),
    static fn () => compared(-1),
    static fn () => words('a b', 7),
    static fn () => counted(5),
    static fn () => any([]),
    static fn () => intdiv(1, 0),
    static fn () => base_convert('1', 40, 10),
    static fn () => str_word_count('a', 9),
    static fn () => count_chars('a', 9),
    static fn () => substr_count('a', ''),
    static fn () => array_rand([], 1),
    static fn () => 1 << -1,
];
$right = [
    static fn () => lines(0),
    static fn () => apart(2),
    static fn () => part(0.5),
    static fn () => rest(3),
    static fn () => shifted(0),
    static fn () => split('a', 'b'),
    static fn () => chunked(1),
    static fn () => pads(''),
    static fn () => str_pad('abc', 2, ''),
    static fn () => decoded('', 0),
    static fn () => based('1', 2),
    static fn () => compared(0),
    static fn () => words('a b', 2),
    static fn () => counted(1),
    static fn () => any([1]),
    static fn () => base_convert('1', 36, 10),
    static fn () => hash_file('crc32', __FILE__),
];
