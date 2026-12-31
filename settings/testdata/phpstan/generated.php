<?php declare(strict_types=1);

$ignoreErrors = [];
$ignoreErrors[] = [
    'rawMessage' => 'Method App\\Third::absent() does not exist.',
    'identifier' => 'method.notFound',
    'count' => 1,
    'path' => __DIR__ . '/src/Deep/Third.php',
];

return ['parameters' => ['ignoreErrors' => $ignoreErrors]];
