<?php

use Brick\Math\BigInteger;

$source = file((new \ReflectionClass(BigInteger::class))->getFileName());
$calls = array_filter($source, static fn(string $line): bool => str_contains($line, '::randomBytes('));
$counts = [];
$count = static function (int $bytes) use (&$counts): string {
    $counts[] = $bytes;

    return str_repeat("\0", $bytes);
};
foreach ([0, 1, 2, 7, 8, 9, 16, 17, 1024] as $bits) {
    BigInteger::randomBits($bits, $count);
    BigInteger::randomBits($bits);
}
foreach ([1, 2, 255, 256, 257] as $range) {
    BigInteger::randomRange(0, $range, $count);
}

return count($calls) === 1
    && (new \ReflectionMethod(BigInteger::class, 'randomBytes'))->isPrivate()
    && array_slice($counts, 0, 8) === [1, 1, 1, 1, 2, 2, 3, 128]
    && min($counts) === 1;
