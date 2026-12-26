<?php

namespace SentCallbacks;

function own(string $a): bool { return $a !== ''; }
function ownTyped(string $a, int $b): bool { return $a !== '' && $b > 0; }
final class Given { public function one(string $a): bool { return $a !== ''; } public static function still(string $a): bool { return $a !== ''; } }
/** @param callable(string, int): bool $f */
function takes(callable $f): bool { return $f('a', 1); }
/** @param array<string, callable(string, int): bool> $fs */
function takesEach(array $fs): bool { return $fs['a']('a', 1); }
/** @param callable(string, int): bool|null $f */
function takesMaybe(?callable $f): bool { return $f === null || $f('a', 1); }
/** @param \Closure(string, int): bool $f */
function takesClosure(\Closure $f): bool { return $f('a', 1); }
final class Holder {
    /** @param callable(string, int): bool $f */
    public function takes(callable $f): bool { return $f('a', 1); }
}

function named(): bool { return takes('is_string'); }
function namedCased(): bool { return takes('strlen'); }
function firstClass(): bool { return takes(is_string(...)); }
function firstClosure(): bool { return takesClosure(is_string(...)); }
function byMethod(Holder $h): bool { return $h->takes('is_string'); }
function byMethodClosure(Holder $h): bool { return $h->takes(is_string(...)); }
function maybe(): bool { return takesMaybe('is_string'); }
function each(): bool { return takesEach(['a' => 'is_string']); }
function eachClosure(): bool { return takesEach(['a' => is_string(...)]); }
function ownNamed(): bool { return takes('SentCallbacks\own'); }
function ownFirst(): bool { return takes(own(...)); }
function ownArrow(): bool { return takes(fn(string $a): bool => $a !== ''); }
function ownMethod(Given $g): bool { return takes([$g, 'one']); }
function ownStatic(): bool { return takes([Given::class, 'still']); }
/** @param callable(string): bool $f */
function documented(callable $f): bool { return takes($f); }
/** @param \Closure(string): bool $f */
function documentedClosure(\Closure $f): bool { return takes($f); }
/** @param callable(): bool $f */
function documentedNone(callable $f): bool { return takes($f); }
function twoTaken(): bool { return takes('str_contains'); }
