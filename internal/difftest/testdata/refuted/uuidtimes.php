<?php

$hexadecimal = static fn (string $digits, string $time): string => dechex(10000 * hexdec($digits) + substr($time, -4));
$summed = static fn (string $digits, string $time): int|float => 10000 * hexdec($digits) + substr($time, -4);

return array_all(['000', '001', '9e9', '0e1', 'fff'], static fn (string $digits): bool => array_all(
    ['00000000', '00000001', '99999999', '1152921504606846975'],
    static fn (string $time): bool => is_int($summed($digits, $time)) && ctype_xdigit($hexadecimal($digits, $time)),
))
    && $summed('fff', '9999') === 40959999
    && $hexadecimal('000', '0000') === '0';
