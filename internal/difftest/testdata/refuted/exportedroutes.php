<?php

declare(strict_types=1);

use Symfony\Component\Routing\Matcher\Dumper\CompiledUrlMatcherDumper;
use Symfony\Component\Routing\Route;
use Symfony\Component\Routing\RouteCollection;

$dumped = static function (mixed $default): ?array {
    $routes = new RouteCollection();
    $routes->add('12', new Route('/a', ['kept' => $default], [], [], 'h.example', ['https'], ['GET']));
    $routes->add('d', new Route('/b/{x}/', ['kept' => $default, 'x' => null], ['x' => '\d+'], [], '{s}.example'));
    try {
        $code = (new CompiledUrlMatcherDumper($routes))->dump();
    } catch (\InvalidArgumentException) {
        return null;
    }
    [, $static, , $dynamic] = eval(substr($code, strlen('<?php')));

    return [$static['/a'][0][0]['kept'], array_values($dynamic)[0][0][0]['kept']];
};
$stringable = new class {
    public function __toString(): string
    {
        return 'route';
    }
};
foreach ([null, true, 1, 1.5, '100%s', "a\nb", ['k' => [1, null]], []] as $value) {
    if ($dumped($value) !== [$value, $value]) {
        return false;
    }
}

return $dumped(fopen('php://memory', 'r')) === [null, null]
    && $dumped(new \stdClass()) === null
    && $dumped($stringable) === null
    && $dumped(static fn (): int => 1) === null
    && (string) (new \ReflectionMethod(CompiledUrlMatcherDumper::class, 'export'))->getReturnType() === 'string';
