<?php

foreach ($logs as $log) {
    echo $log;
}

echo count($logs) > 1 ? 'logs' : 'log';
