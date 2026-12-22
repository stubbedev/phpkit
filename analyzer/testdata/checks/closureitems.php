<?php

declare(strict_types=1);

namespace Checks\ClosureItems;

/**
 * @param array{one: \Closure(\DateTime): mixed, many?: array<callable(\ArrayObject<int, int>): mixed>} $shape
 * @param list<\Closure(\DateTime): mixed>|null $list
 */
function shaped(array $shape, ?array $list = null): void
{
}

/**
 * @template T
 *
 * @param T $value
 * @param array<\Closure(T): mixed> $closures
 */
function templated(mixed $value, array $closures): void
{
}

/** @param array<string, (\Closure(\DateTime, int): mixed)|string> $rules */
function rules(array $rules): void
{
}

function undescribed(array $closures): void
{
}

shaped(['one' => fn ($date) => $date->one(), 'many' => [fn ($object) => $object->many()]], [fn ($date) => $date->listed()]);
templated(new \DateTime(), [fn ($date) => $date->templated()]);
templated(closures: [fn ($date) => $date->reordered()], value: new \DateTime());
templated(5, [fn (int $five) => $five]);
rules(['a' => 'b', 'c' => function ($date, $int) {
    $date->mixedItems();

    return $int->onInt();
}]);
undescribed([fn ($any) => $any->unknown()]);
