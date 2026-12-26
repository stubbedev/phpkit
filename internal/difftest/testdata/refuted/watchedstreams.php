<?php

use Symfony\Component\Process\Pipes\UnixPipes;

return array_all(['', 'input'], static function (string $input): bool {
    $family = PHP_OS_FAMILY === 'Windows' ? STREAM_PF_INET : STREAM_PF_UNIX;
    [$near, $far] = stream_socket_pair($family, STREAM_SOCK_STREAM, 0);
    [$out, $print] = stream_socket_pair($family, STREAM_SOCK_STREAM, 0);
    stream_set_blocking($near, false);
    for ($refused = 0; $input !== '' && $refused < 20; usleep(1000)) {
        $refused = @fwrite($near, str_repeat('a', 65536)) ? 0 : $refused + 1;
    }
    fwrite($print, 'printed');
    $printed = [$out];
    $none = null;
    stream_select($printed, $none, $none, 5);
    $pipes = new UnixPipes(null, false, $input, true);
    $pipes->pipes = [$near, $out];

    return $pipes->readAndWrite(false) === [1 => 'printed'] && isset($pipes->pipes[0]) === ($input !== '');
});
