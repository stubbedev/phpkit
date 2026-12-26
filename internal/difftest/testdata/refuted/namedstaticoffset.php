<?php

use Symfony\Component\ErrorHandler\DebugClassLoader;

/**
 * @final
 * @deprecated
 * @internal since it is named
 */
class NamedAnnotations {}

class NamedAncestor
{
    /** @final */
    public const NAMED = 1;

    /** @final */
    public $named;

    /**
     * @final
     * @internal
     */
    public function named() {}

    /**
     * @param int $added
     *
     * @return int
     */
    public function widened()
    {
        return 1;
    }
}

class NamedDescendant extends NamedAncestor
{
    /** @final */
    public const OWN = 1;

    /** @final */
    public $own;

    /**
     * @final Own.
     * @internal Own.
     */
    public function own() {}

    /**
     * @param int $added
     *
     * @return int
     */
    public function ownWidened()
    {
        return 1;
    }
}

$loader = new DebugClassLoader(static function (): void {});
foreach ([NamedAnnotations::class, NamedAncestor::class, NamedDescendant::class] as $class) {
    $loader->checkAnnotations(new ReflectionClass($class), $class);
}
$held = static fn (string $property): mixed => (new ReflectionProperty(DebugClassLoader::class, $property))->getValue();

return array_all(['final', 'deprecated', 'internal'], static fn (string $property): bool => is_string($held($property)[NamedAnnotations::class]))
    && array_all(
        ['finalMethods', 'internalMethods', 'annotatedParameters', 'returnTypes', 'finalProperties', 'finalConstants'],
        static fn (string $property): bool => count($held($property)[NamedAncestor::class]) === 1 && count($held($property)[NamedDescendant::class]) === 2,
    );
