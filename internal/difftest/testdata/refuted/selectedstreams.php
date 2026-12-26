<?php

use Symfony\Component\Process\Pipes\UnixPipes;

$written = static function (bool $full, mixed $input): ?array {
    [$near, $far] = stream_socket_pair(PHP_OS_FAMILY === 'Windows' ? STREAM_PF_INET : STREAM_PF_UNIX, STREAM_SOCK_STREAM, 0);
    stream_set_blocking($near, false);
    for ($refused = 0; $full && $refused < 20; usleep(1000)) {
        $refused = @fwrite($near, str_repeat('a', 65536)) ? 0 : $refused + 1;
    }
    $pipes = new UnixPipes(null, false, $input, false);
    $pipes->pipes = [$near];
    $left = (new ReflectionMethod($pipes, 'write'))->invoke($pipes);
    fclose($far);

    return $left === null ? null : array_map(static fn (mixed $pipe): bool => $pipe === $near, $left);
};

return $written(false, 'input') === null
    && $written(true, 'input') === [true]
    && $written(true, new ArrayIterator(['input'])) === [true];
