<?php

use Symfony\Component\Uid\Ulid;
use Symfony\Component\Uid\UuidV7;

$then = new DateTimeImmutable('@1700000000');
$made = array_all([Ulid::class, UuidV7::class], static fn (string $class): bool => $class::isValid($class::generate($then))
    && (new $class($class::generate($then)))->getDateTime()->getTimestamp() === 1700000000
    && $class::isValid($class::generate(null)));

return $made
    && (string) (new ReflectionMethod(Ulid::class, 'generate'))->getParameters()[0]->getType() === '?DateTimeInterface'
    && (string) (new ReflectionMethod(UuidV7::class, 'generate'))->getParameters()[0]->getType() === '?DateTimeInterface';
