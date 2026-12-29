<?php

use Symfony\Component\Process\Process;

$environment = ['42' => 'numbered'];
$process = new Process([PHP_BINARY, '-r', 'echo getenv("42");'], null, $environment);
$process->run();

return is_int(array_key_first($environment)) && $process->getOutput() === 'numbered';
