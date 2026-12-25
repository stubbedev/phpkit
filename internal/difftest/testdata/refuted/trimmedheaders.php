<?php

use GuzzleHttp\Psr7\Request;
use GuzzleHttp\Psr7\Response;
use GuzzleHttp\Psr7\ServerRequest;

$stringable = new class {
    public function __toString(): string
    {
        return 'text';
    }
};
$values = ['one', [' two ', "\tthree"], ['a' => 'four', 9 => ''], 5, 1.5, true, null, $stringable, [$stringable], [7], [['deep']], ['good', null], []];

$first = $merged = $refused = 0;
foreach ($values as $value) {
    foreach ([['X-Name' => $value], ['X-Name' => 'before', 'x-name' => $value], [12 => $value]] as $headers) {
        foreach ([
            static fn(): object => new Request('GET', 'http://localhost/', $headers),
            static fn(): object => new Response(200, $headers),
            static fn(): object => new ServerRequest('GET', 'http://localhost/', $headers),
        ] as $create) {
            try {
                $kept = $create()->getHeaders();
            } catch (\InvalidArgumentException) {
                ++$refused;
                continue;
            }
            foreach ($kept as $lines) {
                if (!is_array($lines) || !array_all($lines, static fn(mixed $line): bool => is_string($line))) {
                    return false;
                }
            }
            count($kept['X-Name'] ?? []) > 1 && $kept['X-Name'][0] === 'before' ? ++$merged : ++$first;
        }
    }
}

return $first === 18 && $merged === 9 && $refused === 90;
