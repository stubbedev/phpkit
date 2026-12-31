<?php

$skipped = [];
foreach (glob(__DIR__ . '/generated/*') as $path) {
    $skipped[] = $path;
}

return ['parameters' => ['level' => 9, 'excludePaths' => $skipped]];
