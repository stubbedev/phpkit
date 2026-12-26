<?php

declare(strict_types=1);

use Symfony\Component\Uid\UuidV6;
use Symfony\Component\Uid\UuidV7;

error_clear_last();

$milliseconds = static fn (UuidV6|UuidV7 $uuid): string => $uuid->getDateTime()->format('Uv');
$times = ['1ec9414c-232a-6b00', '1ec9414c-232a-6b01', '1f0fffff-ffff-6fff', '1b21dd21-3814-6000', 'ffffffff-ffff-6fff'];

return array_all($times, static fn (string $time): bool => array_all(
    ['8000', '89e9', '80e1', '8001', 'bfff'],
    static function (string $sequence) use ($time, $milliseconds): bool {
        $uuid = new UuidV6($time.'-'.$sequence.'-0242ac130003');
        $converted = $uuid->toV7();

        return $converted instanceof UuidV7 && UuidV7::isValid((string) $converted) && $milliseconds($converted) === $milliseconds($uuid);
    },
))
    && error_get_last() === null;
