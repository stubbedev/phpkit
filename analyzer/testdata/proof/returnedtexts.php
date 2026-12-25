<?php
namespace ReturnedTexts;

final class Text
{
    /** @throws \RuntimeException */
    public function __toString(): string { throw new \RuntimeException(); }
}

final class Plain
{
    public function __toString(): string { return 'a'; }
}

function returned(Text $t): string { return $t; }
function nullable(Text $t, bool $b): ?string { return $b ? $t : null; }
function either(Text $t): string|int { return $t; }

/** @return callable(Text): string */
function arrow(): callable { return fn(Text $t): string => $t; }

/** @return callable(Text): string */
function closure(): callable { return function (Text $t): string { return $t; }; }

function caughtInner(Text $t): string
{
    try {
        return $t;
    } catch (\RuntimeException) {
        return '';
    }
}

function caught(Text $t): string
{
    try {
        return $t;
    } catch (\TypeError) {
        return '';
    }
}

/** @throws \TypeError */
function declared(Text $t): string { return $t; }

/** @throws \RuntimeException */
function cast(Text $t): string { return (string) $t; }

function plain(Plain $t): string { return $t; }
function kept(Text $t): Text { return $t; }
function passed(Text $t): int { return strlen($t); }
