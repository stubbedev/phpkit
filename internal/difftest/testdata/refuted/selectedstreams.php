<?php

use Symfony\Component\Process\Pipes\UnixPipes;

$written = static function (bool $full, mixed $input): ?array {
    [$near, $far] = stream_socket_pair(STREAM_PF_UNIX, STREAM_SOCK_STREAM, 0);
    stream_set_blocking($near, false);
    while ($full && @fwrite($near, str_repeat('a', 65536))) {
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
