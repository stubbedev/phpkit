<?php

namespace App\Twig;

use App\Order;
use Twig\Extension\AbstractExtension;
use Twig\Extension\GlobalsInterface;

class GlobalsExtension extends AbstractExtension implements GlobalsInterface
{
    public function __construct(private readonly bool $staging, private readonly ?string $theme)
    {
    }

    public function getGlobals(): array
    {
        if ($this->theme === null) {
            return ['staging' => $this->staging, 'always' => new Order(), 'mixed_up' => 1];
        }
        $order = new Order();
        $changed = new Order();
        fill($changed);
        $given = [
            'shop' => ['order' => $order, 'theme' => $this->theme, 'other' => fill(1)],
            'always' => $order,
            'staging' => $this->staging,
            'refilled' => $changed,
            'mixed_up' => 'text',
        ];
        if ($this->staging) {
            $given['banner'] = 'text';
        }

        return $given;
    }
}
