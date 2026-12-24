<?php

$declares = static function (string $constructor): bool {
    $code = 'require $argv[1]; class Changed extends Symfony\Component\String\ByteString { public function __construct('
        .$constructor.') { } } echo "declared";';
    $php = proc_open([\PHP_BINARY, '-d', 'display_errors=0', '-r', $code, '--', dirname((new \ReflectionClass(\Composer\Autoload\ClassLoader::class))->getFileName(), 2).'/autoload.php'], [1 => ['pipe', 'w'], 2 => ['pipe', 'w']], $pipes);
    $output = stream_get_contents($pipes[1]);
    proc_close($php);

    return $output === 'declared';
};

return $declares('string $text = "", int $more = 0') && !$declares('int $size, array $more') && !$declares('string $text, int $more');
