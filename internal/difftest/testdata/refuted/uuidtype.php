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

$own = [
    MaxUuid::class => -1, NilUuid::class => -1, UuidV1::class => 1, UuidV3::class => 3, UuidV4::class => 4,
    UuidV5::class => 5, UuidV6::class => 6, UuidV7::class => 7, UuidV8::class => 8,
];
foreach ($own as $class => $value) {
    $constant = new \ReflectionClassConstant($class, 'TYPE');
    if ($constant->hasType() || $constant->getValue() !== $value || !is_subclass_of($class, Uuid::class)) {
        return false;
    }
}

return !(new \ReflectionClassConstant(Uuid::class, 'TYPE'))->hasType();
