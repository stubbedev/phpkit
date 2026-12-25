<?php

namespace UnknownConstantsChecked;

\define('UnknownConstantsChecked\GIVEN', rand(1, 3));

final class Sizes
{
    public const ONE = GIVEN + 1;
    public const TWO = self::ONE * 2;
    public const REST = GIVEN % 4;
    public const MASK = self::REST | self::REST;
    public const EITHER = GIVEN + GIVEN;
    public int $size = self::TWO + 1;

    /** @return list<mixed> */
    public function all(): array
    {
        $one = self::ONE;
        $two = self::TWO;
        $rest = self::REST;
        $mask = self::MASK;
        $either = self::EITHER;

        return [$one, $two, $rest, $mask, $either];
    }
}

echo count((new Sizes())->all());
