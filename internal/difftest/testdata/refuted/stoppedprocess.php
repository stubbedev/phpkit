<?php

use Symfony\Component\Process\Process;

$timeout = 20;
$process = new Process([PHP_BINARY, '-r', 'sleep(60);']);
$process->start();
$ran = $process->isRunning();
$started = hrtime(true);
$process->stop($timeout);

return $ran && hrtime(true) - $started < $timeout * 1_000_000_000;
