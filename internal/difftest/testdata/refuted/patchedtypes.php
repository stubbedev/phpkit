<?php

use Symfony\Component\ErrorHandler\DebugClassLoader;

$file = tempnam(sys_get_temp_dir(), 'patched');
file_put_contents($file, <<<'PHP'
<?php

namespace PatchedTypes;

class Patched implements \IteratorAggregate
{
    #[\ReturnTypeWillChange]
    public function getIterator()
    {
        return new \ArrayIterator([]);
    }

    public function qualified()
    {
        return new \ArrayObject();
    }

    public function relative()
    {
        return new Other();
    }
}

class Other
{
}
PHP);
require $file;

$undefined = [];
set_error_handler(static function (int $level, string $message) use (&$undefined): bool {
    $undefined[] = $message;

    return true;
});
$loader = new DebugClassLoader(static fn () => null);
(new ReflectionProperty($loader, 'patchTypes'))->setValue($loader, ['php' => '8.1', 'deprecations' => true, 'force' => 'docblock']);
$patch = new ReflectionMethod($loader, 'patchMethod');
$patch->invoke($loader, new ReflectionMethod('PatchedTypes\Patched', 'qualified'), '\Doctrine\Inflector\Inflector', '', '\Doctrine\Inflector\Inflector');
$patch->invoke($loader, new ReflectionMethod('PatchedTypes\Patched', 'relative'), 'Other', $file, 'Other');
$patched = file_get_contents($file);
(new ReflectionProperty($loader, 'patchTypes'))->setValue($loader, ['php' => null, 'deprecations' => true, 'force' => null]);
$deprecations = $loader->checkAnnotations(new ReflectionClass('PatchedTypes\Patched'), 'PatchedTypes\Patched');
restore_error_handler();
unlink($file);

return $undefined === []
    && str_contains($patched, '@return Inflector')
    && str_contains($patched, '@return Other')
    && str_contains(implode("\n", $deprecations), 'Method "IteratorAggregate::getIterator()" might add "\Traversable" as a native return type declaration in the future.');
