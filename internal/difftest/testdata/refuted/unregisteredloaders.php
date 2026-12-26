<?php

use Symfony\Component\ErrorHandler\DebugClassLoader;

final class UnregisteredLoaders
{
    public static function load(string $class): void {}

    public function find(string $class): void {}

    public function __invoke(string $class): void {}
}

function unregisteredLoader(string $class): void {}

$loaders = ['unregisteredLoader', 'UnregisteredLoaders::load', [UnregisteredLoaders::class, 'load'], [new UnregisteredLoaders(), 'find'], new UnregisteredLoaders(), static function (string $class): void {}, strlen(...)];
array_map(spl_autoload_register(...), $loaders);
$registered = spl_autoload_functions();
DebugClassLoader::enable();
$wrapped = spl_autoload_functions();
DebugClassLoader::enable();
$kept = spl_autoload_functions();
DebugClassLoader::disable();
$restored = spl_autoload_functions();
array_map(spl_autoload_unregister(...), $loaders);

return count($wrapped) === count($registered)
    && array_all($wrapped, static fn (mixed $loader): bool => is_array($loader) && $loader[0] instanceof DebugClassLoader && $loader[1] === 'loadClass')
    && $kept === $wrapped
    && $restored === $registered;
