<?php

use Symfony\Component\Config\FileLocator;
use Symfony\Component\ErrorHandler\ErrorHandler;
use Symfony\Component\Routing\Loader\PhpFileLoader;

$configured = (new ReflectionProperty(ErrorHandler::class, 'configureException'))->getValue(new ErrorHandler());
$file = tempnam(sys_get_temp_dir(), 'routes');
file_put_contents($file, '<?php return static function (): void {};');
$routes = (new PhpFileLoader(new FileLocator()))->load($file);
file_put_contents($file, '<?php return Symfony\Component\Routing\Loader\ProtectedPhpFileLoader::class;');
$scoped = Closure::bind(static fn ($path) => include $path, null, 'Symfony\Component\Routing\Loader\ProtectedPhpFileLoader');
$scope = $scoped($file);
unlink($file);

return $configured instanceof Closure && count($routes) === 0 && $scope === 'Symfony\Component\Routing\Loader\ProtectedPhpFileLoader';
