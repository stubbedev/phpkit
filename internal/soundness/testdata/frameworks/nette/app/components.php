<?php

namespace App;

use Nette\Application\UI\Component;
use Nette\Forms\Form;

final class Counter extends Component
{
    public function count(): int
    {
        return 3;
    }
}

final class Panel extends Component
{
    protected function createComponentCounter(): Counter
    {
        return new Counter();
    }

    protected function createComponentInner(): Panel
    {
        return new Panel();
    }

    protected function createComponentForm(): Form
    {
        $form = new Form();
        $form->addText('title');
        $form->addContainer('address')->addText('city');

        return $form;
    }

    public function reads(): void
    {
        $counter = $this->getComponent('counter');
        $count = $counter->count();
        $offset = $this['counter'];
        $deep = $this->getComponent('inner-counter');
        $deepOffset = $this['inner-inner'];
        $title = $this->getComponent('form-title');
        $address = $this->getComponent('form-address');
        $city = $this->getComponent('form-address-city');
    }

    public function lenient(string $name): void
    {
        $counter = $this->getComponent('counter', false);
        $absent = $this->getComponent('absent', false);
        $any = $this->getComponent($name, false);
        $has = isset($this['counter']);
    }
}

function panels(): void
{
    $panel = new Panel();
    $counter = $panel->getComponent('counter');
    $components = $panel->getComponents();
}
