<?php

use Symfony\Component\ErrorHandler\DebugClassLoader;

foreach (['strpos', 'strrpos'] as $function) {
    $types = array_map(strval(...), (new \ReflectionFunction($function))->getReturnType()->getTypes());
    sort($types);
    if ($types !== ['false', 'int']) {
        return false;
    }
}

foreach ([false, 0, 3] as $position) {
    if (!is_int(1 + $position)) {
        return false;
    }
}

$file = tempnam(sys_get_temp_dir(), 'patch');
file_put_contents($file, "<?php\n\nnamespace Patched\\Space;\n\nclass Method\n{\n    public function one()\n    {\n    }\n}\n");
require $file;
$loader = new DebugClassLoader(static function (): void {});
$patch = new \ReflectionMethod($loader, 'patchMethod');
$patch->invoke($loader, new \ReflectionMethod('Patched\Space\Method', 'one'), '\Other\Space\Held|Near|\Third\Held|null', $file, 'mixed');
$patched = file_get_contents($file);
unlink($file);

return $patch->isPrivate() && str_contains($patched, 'use Other\Space\Held;') && str_contains($patched, 'use Third\Held as HeldFIXME;');
