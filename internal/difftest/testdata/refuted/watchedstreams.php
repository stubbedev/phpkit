<?php

use Symfony\Component\Process\Pipes\UnixPipes;

return array_all(['', str_repeat('a', 1 << 24)], static function (string $input): bool {
    [$near, $far] = stream_socket_pair(STREAM_PF_UNIX, STREAM_SOCK_STREAM, 0);
    [$out, $print] = stream_socket_pair(STREAM_PF_UNIX, STREAM_SOCK_STREAM, 0);
    fwrite($print, 'printed');
    $pipes = new UnixPipes(null, false, $input, true);
    $pipes->pipes = [$near, $out];

    return $pipes->readAndWrite(false) === [1 => 'printed'] && isset($pipes->pipes[0]) === ($input !== '');
});
