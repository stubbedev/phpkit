<?php

namespace App\EventListener;

use App\Line;
use App\Order;
use Twig\Environment as TwigEnvironment;

class GlobalsListener
{
    private TwigEnvironment $own;

    public function __construct(private readonly TwigEnvironment $twig, private ?Order $basket = null)
    {
        $this->own = new TwigEnvironment();
    }

    public function onRequest(Order $latest, $anything, Line $changed): void
    {
        $changed = $anything;
        $this->twig->addGlobal('basket', $this->basket);
        $this->twig->addGlobal('latest', $latest);
        $this->twig->addGlobal('featured', new Line());
        $this->twig->addGlobal('version', 3);
        $this->twig->addGlobal('version', '3.1');
        $this->twig->addGlobal('debug', false);
        $this->twig->addGlobal('anything', $anything);
        $this->twig->addGlobal('changed', $changed);
        $this->own->addGlobal('hidden', $latest);
        $latest->addGlobal('wrong', 1);
    }

    public function configure(TwigEnvironment $twig): void
    {
        $twig->addGlobal('site', 5);
        $listed = ['order' => new \App\Order()];
        $twig->addGlobal('listed', $listed);
        $local = new TwigEnvironment();
        $local->addGlobal('local', 1);
    }
}
