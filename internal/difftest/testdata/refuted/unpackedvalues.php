<?php

use Symfony\Component\Uid\BinaryUtil;

return array_all(range(0, 64), static function (int $length): bool {
    $digits = array_map(static fn (string $byte): string => BinaryUtil::toBase(str_repeat($byte, $length), BinaryUtil::BASE10), ["\0", "\1", "\xff"]);

    return ($digits[0] === '') === ($length < 2) && array_all($digits, static fn (string $number): bool => $number === '' || ctype_digit($number));
});
