<?php

use Symfony\Component\Config\FileLocator;
use Symfony\Component\Routing\Loader\Configurator\Routes;
use Symfony\Component\Routing\Loader\PhpFileLoader;

$missing = !class_exists(Routes::class);
$file = tempnam(sys_get_temp_dir(), 'routes');
file_put_contents($file, '<?php return new Symfony\Component\Routing\RouteCollection();');
(new PhpFileLoader(new FileLocator()))->load($file);
unlink($file);

return $missing && class_exists(Routes::class, false);
