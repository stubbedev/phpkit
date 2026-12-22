<?php

namespace Strict\Undeclared;

final class Holder
{
    public function property(\stdClass $open): int
    {
        if (!$this->missing) {
            return 1;
        }
        if (!$open->any) {
            return 2;
        }

        return $this->other->deeper ? 3 : 4;
    }

    public function repeated(bool $flag): int
    {
        if (!$this->missing) {
            return 1;
        }

        return $this->missing && $flag ? 2 : 3;
    }

    public function compared(mixed $known): int
    {
        if ($this->missing !== null && $this->missing) {
            return 1;
        }

        return $known !== null && $known ? 2 : 3;
    }

    public function staticProperty(): int
    {
        return !self::$missing ? 1 : 2;
    }

    public function constant(): int
    {
        return !self::MISSING ? 1 : 2;
    }

    public function method(): int
    {
        return !$this->missing() ? 1 : 2;
    }

    public function call(): int
    {
        return !self::absent() ? 1 : (!missing() ? 2 : 3);
    }
}

function filters(int $i, string $text, mixed $unknown): void
{
    $label = $text . ' ' . $unknown;
    var_dump(array_filter([$label, $i > 3 ? false : $label]));
    var_dump(array_filter([$text, $i > 3 ? false : $text]));
}
