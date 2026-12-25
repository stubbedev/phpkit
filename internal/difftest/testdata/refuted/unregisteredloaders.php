<?php

final class UnregisteredLoaders
{
    public static function load(string $class): void {}

    public function find(string $class): void {}

    public function __invoke(string $class): void {}

    public static function registeredAgain(): bool
    {
        $functions = spl_autoload_functions();
        foreach ($functions as $function) {
            spl_autoload_unregister($function);
        }
        $emptied = spl_autoload_functions() === [];
        foreach ($functions as $function) {
            spl_autoload_register($function);
        }

        return $emptied && spl_autoload_functions() === $functions;
    }
}

function unregisteredLoader(string $class): void {}

$loaders = ['unregisteredLoader', 'UnregisteredLoaders::load', [UnregisteredLoaders::class, 'load'], [new UnregisteredLoaders(), 'find'], new UnregisteredLoaders(), static function (string $class): void {}, strlen(...)];
array_map(spl_autoload_register(...), $loaders);
$kept = UnregisteredLoaders::registeredAgain();
array_map(spl_autoload_unregister(...), $loaders);

return $kept;
