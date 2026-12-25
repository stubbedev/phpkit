<?php

use Symfony\Component\Config\FileLocator;
use Symfony\Component\Routing\Loader\AttributeClassLoader;
use Symfony\Component\Routing\Loader\AttributeDirectoryLoader;
use Symfony\Component\Routing\Loader\Psr4DirectoryLoader;
use Symfony\Component\Routing\Route;

$directory = sys_get_temp_dir().DIRECTORY_SEPARATOR.uniqid('sortedfiles', true);
$files = [];
try {
    mkdir($directory);
    mkdir($directory.DIRECTORY_SEPARATOR.'inner');
    foreach (['b.php', 'a.php', 'c.txt', 'inner'.DIRECTORY_SEPARATOR.'d.php'] as $name) {
        $files[] = $file = $directory.DIRECTORY_SEPARATOR.$name;
        file_put_contents($file, '<?php return [];');
    }
    $locator = new FileLocator();
    $found = (new Psr4DirectoryLoader($locator))->load(['path' => $directory, 'namespace' => 'Sorted\Files'], 'attribute');
    $classes = new class extends AttributeClassLoader {
        protected function configureRoute(Route $route, ReflectionClass $class, ReflectionMethod $method, object $attr): void
        {
        }
    };
    $described = (new AttributeDirectoryLoader($locator, $classes))->load($directory, 'attribute');

    return $found->all() === [] && $described->all() === [];
} finally {
    array_map(unlink(...), $files);
    rmdir($directory.DIRECTORY_SEPARATOR.'inner');
    rmdir($directory);
}
