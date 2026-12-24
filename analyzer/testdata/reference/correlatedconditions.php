<?php

namespace CorrelatedConditions;

class Atomic
{
}
class NamedObject extends Atomic
{
}
class ObjectShape extends Atomic
{
}
class Data
{
    /** @return list<int>|null */
    public function assertions(string $s): ?array
    {
        return $s === '' ? null : [1, 2];
    }

    public function isTrue(): bool
    {
        return true;
    }
}

class T
{
    private static function allowed(Atomic $a): bool
    {
        return $a instanceof NamedObject;
    }

    private static function data(string $s): ?Data
    {
        return $s === '' ? null : new Data();
    }

    public function negatedConjunct(bool $a, Atomic $t): int
    {
        if ($a && self::allowed($t)) {
            return 1;
        }
        if ($a && !self::allowed($t)) {
            return 2;
        }

        return 3;
    }

    public function negatedLocals(bool $a, bool $b): int
    {
        if ($a && $b) {
            return 1;
        }
        if ($a && !$b) {
            return 2;
        }

        return 3;
    }

    public function chained(bool $a, Atomic $t): int
    {
        if ($a && self::allowed($t)) {
            return 1;
        } elseif ($t instanceof ObjectShape) {
            return 4;
        } elseif ($a) {
            if (!self::allowed($t)) {
                return 2;
            }
        }

        return 3;
    }

    public function ternary(bool $strict, ?Atomic $t): int
    {
        $sub = $strict && $t instanceof NamedObject ? $t : null;
        if ($t && !$t instanceof NamedObject && $sub === null) {
            return 1;
        }

        return 2;
    }

    public function ternarySimple(?Atomic $t): int
    {
        $sub = $t instanceof NamedObject ? $t : null;
        if ($t && !$t instanceof NamedObject && $sub === null) {
            return 1;
        }

        return 2;
    }

    public function nullsafe(string $s): int
    {
        if (count(self::data($s)?->assertions($s) ?? []) > 1 && !self::data($s)?->isTrue()) {
            return 1;
        }

        return 2;
    }

    public function nullsafeLocal(?Data $d, string $s): int
    {
        if (count($d?->assertions($s) ?? []) > 1 && !$d?->isTrue()) {
            return 1;
        }

        return 2;
    }

    public function truthy(?Data $d, string $s): int
    {
        if (($d?->assertions($s) ?? []) && !$d?->isTrue()) {
            return 1;
        }

        return 2;
    }

    public function maybeEmpty(?Data $d, string $s): int
    {
        if (count($d?->assertions($s) ?? []) >= 0 && !$d?->isTrue()) {
            return 1;
        }

        return 2;
    }

    public function otherFallback(?Data $d, string $s): int
    {
        if (count($d?->assertions($s) ?? [1, 2]) > 1 && !$d?->isTrue()) {
            return 1;
        }

        return 2;
    }

    public function reassigned(bool $strict, ?Atomic $t, ?Atomic $u): int
    {
        $sub = $strict && $t instanceof NamedObject ? $t : null;
        $t = $u;
        if ($t && !$t instanceof NamedObject && $sub === null) {
            return 1;
        }

        return 2;
    }

    public function widerClass(bool $strict, Atomic $t): int
    {
        $sub = $strict && $t instanceof NamedObject ? $t : null;
        if (!$t instanceof ObjectShape && $sub === null) {
            return 1;
        }

        return 2;
    }
}
