<?php

namespace Answering;

function nameless(): int
{
    $basket = new class () extends Basket {
        public function steps(): int
        {
            \sort($this->sorted);
            $this->label = null;

            return 3;
        }

        public function lends(): int
        {
            blanked($this->note);

            return 3;
        }

        /** @var list<int> */
        public array $sorted = [2, 1];
    };
    $basket->label = 'label';
    $basket->note = 'note';
    $basket->add('item');

    return \strlen($basket->label) + \strlen($basket->note);
}

function blanked(?string &$text): void
{
    $text = null;
}
