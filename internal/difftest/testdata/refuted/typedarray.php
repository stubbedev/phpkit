<?php

use Symfony\Component\Uid\Ulid;
use Symfony\Component\Uid\UuidV7;

return array_all([[Ulid::class, 'rand'], [UuidV7::class, 'rand'], [UuidV7::class, 'seedParts']], static function (array $held): bool {
    [$class, $name] = $held;
    $class::generate(new DateTimeImmutable('9999-01-01'));
    $class::generate();
    $class::generate(new DateTimeImmutable());
    $property = new ReflectionProperty($class, $name);
    try {
        $property->setValue(null, false);
    } catch (TypeError) {
        return $property->isPrivate() && array_all($property->getValue(), static fn (mixed $part): bool => is_int($part));
    }

    return false;
});
