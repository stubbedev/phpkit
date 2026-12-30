<?php

namespace App\Service;

use Symfony\Contracts\Service\Attribute\Required;

class Reports
{
    public function __construct(private string $directory)
    {
    }

    #[Required]
    public function setClock(object $clock): void
    {
    }

    public function setLogger(object $logger): void
    {
    }

    public function warmUp(): void
    {
    }

    public function onPaid(): void
    {
    }

    public static function create(): self
    {
        return new self('/tmp');
    }

    public function unused(): void
    {
    }
}
