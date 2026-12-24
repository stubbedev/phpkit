<?php

$rewrites = static function (mixed $event): bool {
    try {
        @$event['method'] = 'on';
    } catch (\Error) {
        return true;
    }
    $event['method'] = 'on' . $event['method'];
    $event['method'] = '__invoke';

    return $event['method'] === '__invoke';
};

return array_all([null, false, true, 1, 1.5, '', 'event', [], ['method' => 1], new \ArrayObject(), new \stdClass(), static fn () => 1], $rewrites);
