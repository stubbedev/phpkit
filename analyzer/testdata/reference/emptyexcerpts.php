<?php
namespace EmptyExcerpts;
/** @param non-empty-string $x */
function some(string $x): void { echo strlen($x) > 0 ? 'some ' : 'EMPTY '; }
/** @param non-falsy-string $x */
function truthy(string $x): void { echo $x ? 'truthy ' : 'FALSY '; }
function trimmed(string $x): void { if (trim($x) !== '') { some($x); } }
function returned(string $x): void { if (trim($x) === '') { return; } some($x); }
function loosely(string $x): void { if (rtrim($x, '/') != '') { some($x); } }
function told(mixed $x): void { if (is_string($x) && ltrim($x) !== '') { some($x); } }
function tested(string $x): void { if (trim($x)) { truthy($x); } }
function named(string $x): void { if (strtolower($x) === 'abc') { some($x); } }
function part(string $x): void { if ('' !== substr($x, 1)) { some($x); } }
function given(?string $x): string { return $x === null || trim($x) === '' ? 'none' : $x; }

function other(string $x): void { if (trim($x) === '') { some($x); } }
function zero(string $x): void { if (trim($x) !== '') { truthy($x); } }
function absent(string $x): void { if (strstr($x, 'a') !== '') { some($x); } }
function converted(string $x): void { if (mb_convert_kana($x, 'N')) { truthy($x); } }
function compared(string $x, string $y): void { if (trim($x) !== $y) { some($x); } }
foreach (['trimmed', 'returned', 'loosely', 'told', 'tested', 'named', 'part', 'other', 'zero', 'absent', 'converted'] as $f) {
    echo $f, ' ';
    foreach (['', ' ', '0', 'ABC'] as $x) {
        (__NAMESPACE__ . "\\$f")($x);
    }
    echo "\n";
}
