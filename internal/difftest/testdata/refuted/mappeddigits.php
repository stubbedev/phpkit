<?php

use Symfony\Component\Uid\BinaryUtil;

set_error_handler(static function (int $level, string $message): never {
    throw new \ErrorException($message, 0, $level);
});

try {
    $letters = ['' => 'abcdefghij', 'a' => 0, 'b' => 1, 'c' => 2, 'd' => 3, 'e' => 4, 'f' => 5, 'g' => 6, 'h' => 7, 'i' => 8, 'j' => 9];
    $read = 0;
    foreach (["\0\1", 'ab', "\xff\xff", 'sixteen bytes ok', str_repeat("\xff", 64), random_bytes(32)] as $bytes) {
        foreach ([$letters, BinaryUtil::BASE10, BinaryUtil::BASE58] as $map) {
            $digits = BinaryUtil::toBase($bytes, $map);
            if (ltrim(BinaryUtil::fromBase($digits, $map), "\0") !== ltrim($bytes, "\0")) {
                return false;
            }
            $read += strlen($digits);
        }
    }

    try {
        BinaryUtil::fromBase('abz', $letters);
    } catch (\ErrorException $unknown) {
        return $read > 0 && $unknown->getMessage() === 'Undefined array key "z"';
    }

    return false;
} finally {
    restore_error_handler();
}
