<?php

use Symfony\Component\ErrorHandler\DebugClassLoader;

trait InheritedPart {}

abstract class InheritedParent implements Countable {}

final class InheritedHeir extends InheritedParent implements IteratorAggregate, Stringable
{
    use InheritedPart;

    public function count(): int
    {
        return 0;
    }

    public function getIterator(): Iterator
    {
        return new EmptyIterator();
    }

    public function __toString(): string
    {
        return '';
    }
}

$interfaces = new ReflectionMethod(DebugClassLoader::class, 'getOwnInterfaces');
$loader = new DebugClassLoader(static function (string $class): void {});

$names = static function (string $class, ?string $parent) use ($interfaces, $loader): array {
    $inherited = $interfaces->invoke($loader, $class, $parent);
    if ($parent) {
        $inherited[$parent] = $parent;
    }

    return $inherited + class_uses($class, false);
};

$named = true;
foreach (get_declared_classes() as $class) {
    $named = $named && array_all($names($class, get_parent_class($class) ?: null), static fn (mixed $name, mixed $key): bool => is_string($name) && $name === $key);
}

try {
    $unknown = [] + @class_uses('no class', false);
} catch (TypeError) {
    $unknown = null;
}

return $named
    && array_keys($names(InheritedHeir::class, InheritedParent::class)) === [IteratorAggregate::class, Stringable::class, InheritedParent::class, InheritedPart::class]
    && $unknown === null;
