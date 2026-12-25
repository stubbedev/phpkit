<?php

use Symfony\Component\Process\Pipes\UnixPipes;

/** @param array<mixed>|null $write */
function watched(?array $write): int|false
{
    $read = $except = null;

    return stream_select($read, $write, $except, 0);
}

$pipes = new class(false, false, 'text', true) extends UnixPipes {
    protected function write(): ?array
    {
        return ['no stream'];
    }
};
$pipes->pipes = [fopen('php://temp', 'r')];
$refused = 0;
foreach ([static fn () => $pipes->readAndWrite(false), static fn () => watched(['no stream'])] as $call) {
    try {
        $call();
    } catch (ValueError $error) {
        $refused += (int) str_contains($error->getMessage(), 'No stream arrays');
    }
}

return $refused === 2;
