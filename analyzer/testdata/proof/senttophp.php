<?php

namespace SentToPHP;

/** @param callable(string, int): bool $f */
function takes(callable $f): bool { return $f('a', 1); }
/** @param array<string, callable(string, int): bool> $fs */
function takesEach(array $fs): bool { return $fs['a']('a', 1); }
function own(string $a): bool { return $a !== ''; }
function named(): bool { return takes('is_string'); }
function firstClass(): bool { return takes(is_string(...)); }
function each(): bool { return takesEach(['a' => 'is_string']); }
function ownArrow(): bool { return takes(fn(string $a): bool => $a !== ''); }
function ownNamed(): bool { return takes('SentToPHP\own'); }
