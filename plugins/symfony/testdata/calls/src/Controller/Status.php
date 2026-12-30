<?php

namespace App\Controller;

final class Status
{
    public function index(): string
    {
        return 'ok';
    }

    public function __invoke(): string
    {
        return $this->index();
    }
}
