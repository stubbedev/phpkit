<?php

use Symfony\Component\Uid\MaxUuid;
use Symfony\Component\Uid\NilUuid;
use Symfony\Component\Uid\Uuid;
use Symfony\Component\Uid\UuidV1;
use Symfony\Component\Uid\UuidV3;
use Symfony\Component\Uid\UuidV4;
use Symfony\Component\Uid\UuidV5;
use Symfony\Component\Uid\UuidV6;
use Symfony\Component\Uid\UuidV7;
use Symfony\Component\Uid\UuidV8;

final class OwnUuid extends Uuid {}

$made = [];
foreach ([Uuid::class, OwnUuid::class, MaxUuid::class, NilUuid::class, UuidV1::class, UuidV3::class, UuidV4::class, UuidV5::class, UuidV6::class, UuidV7::class, UuidV8::class] as $class) {
    foreach (['8', '9', 'a', 'b', 'c', '0'] as $variant) {
        foreach (range(0, 15) as $version) {
            $made[] = [$class, sprintf('01234567-89ab-%xdef-%s123-456789abcdef', $version, $variant)];
        }
    }
    $made[] = [$class, '00000000-0000-0000-0000-000000000000'];
    $made[] = [$class, 'FFFFFFFF-ffff-ffff-ffff-ffffffffffff'];
    $made[] = [$class, 'not a uuid'];
}

$classes = [];
foreach ($made as [$class, $text]) {
    try {
        $uuid = $class::fromString($text);
    } catch (\InvalidArgumentException) {
        continue;
    }
    if (!$uuid instanceof $class) {
        return false;
    }
    $classes[$uuid::class] = true;
}

return count($classes) === 11 && (string) (new \ReflectionMethod(Uuid::class, 'fromString'))->getReturnType() === 'static';
