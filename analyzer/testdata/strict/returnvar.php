<?php

declare(strict_types=1);

namespace ReturnVar;

final class Digits
{
    public function __construct(private string $value)
    {
    }

    /** @return positive-int */
    public function count(): int
    {
        /** @var positive-int */
        return strlen($this->value) - 1;
    }

    /** @return positive-int */
    public function otherVariable(int $n): int
    {
        /** @var positive-int $other */
        return $n;
    }

    /** @return positive-int */
    public function wrongType(int $n): int
    {
        /** @var non-negative-int */
        return $n;
    }

    /** @return \Closure(int): numeric-string */
    public function closure(): \Closure
    {
        return static function (int $n): string {
            /** @var numeric-string */
            return str_repeat('1', $n);
        };
    }
}
