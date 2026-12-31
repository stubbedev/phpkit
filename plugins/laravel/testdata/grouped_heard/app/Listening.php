<?php

namespace App;

final class Listening
{
    public function boot(object $events): void
    {
        $events->listen('*', static function (string $event, array $given): void {
            $given[0]->author_id = [];
        });
    }
}
