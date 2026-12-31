<?php

namespace App\Components;

use App\Line;
use App\Order;
use Symfony\UX\TwigComponent\Attribute\AsTwigComponent;
use Symfony\UX\TwigComponent\Attribute\ExposeInTemplate;

#[AsTwigComponent]
class Alert
{
    public string $type = 'info';
    public ?Order $order = null;
    public static int $made = 0;
    private int $secret = 1;

    #[ExposeInTemplate('first', getter: 'firstLine()')]
    private ?Line $line = null;

    #[ExposeInTemplate(destruct: true)]
    private array $more = [];

    /** @var array{owner: Order, count: int, maybe?: Order} */
    #[ExposeInTemplate(destruct: true)]
    private array $extra = [];

    public function firstLine(): Line {}

    #[ExposeInTemplate]
    public function getBuyer(): Order {}

    /** @return list<Line> */
    #[ExposeInTemplate('rows')]
    public function lines(): array {}

    public function getLatest(): Order {}
}
