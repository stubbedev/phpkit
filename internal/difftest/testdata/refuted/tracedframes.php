<?php

$child = <<<'PHP'
require $argv[1];

if (!function_exists('xdebug_get_function_stack')) {
    function xdebug_get_function_stack(): array
    {
        return [
            ['function' => 'TracedFrames->dynamic', 'type' => 'dynamic', 'class' => 'TracedFrames', 'file' => '', 'line' => 1, 'params' => []],
            ['function' => 'fixed', 'type' => 'static', 'class' => 'TracedFrames', 'file' => '', 'line' => 1, 'params' => []],
        ];
    }
}

final class TracedFrames
{
    public function dynamic(): array
    {
        return self::fixed();
    }

    public static function fixed(): array
    {
        return (new Symfony\Component\ErrorHandler\Error\FatalError('', 0, ['file' => '', 'line' => 1], 0))->getTrace();
    }
}

$types = [];
foreach ((new TracedFrames())->dynamic() as $frame) {
    $types[$frame['type'] ?? ''] = isset($frame['args']) && !isset($frame['params']);
}
echo json_encode(($types['->'] ?? false) && ($types['::'] ?? false));
PHP;

$autoload = dirname((new ReflectionClass(Composer\Autoload\ClassLoader::class))->getFileName(), 2) . '/autoload.php';
$process = proc_open([PHP_BINARY, '-d', 'xdebug.mode=develop', '-r', $child, '--', $autoload], [1 => ['pipe', 'w']], $pipes);
$printed = stream_get_contents($pipes[1]);

return proc_close($process) === 0 && $printed === 'true';
