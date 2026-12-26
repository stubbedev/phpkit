<?php

use Symfony\Component\ErrorHandler\DebugClassLoader;

final class ReflectorKinds
{
    /** @kind constant */
    public const CONSTANT = 1;

    /** @kind property */
    public $property;

    /** @kind method */
    public function method(): void {}
}

$parse = new ReflectionMethod(DebugClassLoader::class, 'parsePhpDoc');
$loader = new DebugClassLoader(static function (): void {});
preg_match('/@param (\S+) \$reflector/', $parse->getDocComment(), $documented);
$kinds = ['constant' => new ReflectionClassConstant(ReflectorKinds::class, 'CONSTANT'), 'property' => new ReflectionProperty(ReflectorKinds::class, 'property'), 'method' => new ReflectionMethod(ReflectorKinds::class, 'method')];

return (string) $parse->getParameters()[0]->getType() === Reflector::class
    && array_all(explode('|', $documented[1]), static fn (string $class): bool => is_a(ltrim($class, '\\'), Reflector::class, true))
    && array_all($kinds, static fn (Reflector $reflector, string $kind): bool => $parse->invoke($loader, $reflector)['kind'] === [$kind]);
