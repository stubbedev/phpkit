<?php

declare(strict_types=1);

namespace MixedAssignments;

use Vendor\Absent;
use Vendor\AbsentContract;

final class Forms
{
    public mixed $loose = null;
    public int $typed = 0;
    public static mixed $shared = null;

    /** @param array<string, mixed> $row */
    public function forms(mixed $value, array $row): void
    {
        $plain = $value;
        $joined ??= $value;
        [$first, 'b' => $second] = $row;
        foreach ($value as $key => $item) {
            echo 'x';
        }
        $row['a'] = $value;
        self::$shared = $value;
        $this->loose = $value;
        $this->typed = $value;
        $_ignored = $value;
        $linked = &$value;
        /** @var int $said */
        $said = $value;
    }

    public function narrowedLater(mixed $value): int
    {
        $kept = $value;
        $checked = $value;
        if (!is_int($checked)) {
            return 0;
        }
        $either = $value;
        if (!is_string($either)) {
            $either = 'a';
        }
        return $checked;
    }

    public function stillMixed(mixed $value): void
    {
        $seen = $value;
        if (is_int($seen)) {
            echo $seen;
        }
    }

    public function passedOn(mixed $value): void
    {
        $this->takesInt($value);
        $copy = $value;
    }

    private function takesInt(int $number): void
    {
        echo $number;
    }

    public function shortCircuit(mixed $value, bool $on): void
    {
        if ($on || $found = $value) {
            echo 'x';
        }
    }
}

final class Unknowns
{
    public function parameter(Absent $given, mixed $value): void
    {
        $lost = $value;
    }

    public function afterStaticCall(mixed $value): void
    {
        $before = $value;
        Absent::make();
        $after = $value;
    }

    public function created(): void
    {
        $object = new Absent();
    }
}

final class UnknownParent extends Absent
{
    public function untouched(mixed $value): void
    {
        $lost = $value;
    }
}

final class UnknownInterface implements AbsentContract
{
    public function untouched(mixed $value): void
    {
        $lost = $value;
    }
}
