<?php

use Symfony\Component\Process\Process;

$timeout = 20;
$process = new Process(['sleep', '60']);
$process->start();
$started = hrtime(true);
$process->stop($timeout);

return $process->getTermSignal() === 15 && hrtime(true) - $started < $timeout * 1_000_000_000;
