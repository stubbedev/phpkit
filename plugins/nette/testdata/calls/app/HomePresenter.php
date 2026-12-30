<?php

namespace App;

use Nette\Application\UI\Form;
use Nette\Application\UI\Presenter;

final class HomePresenter extends Presenter
{
    public function injectPrices(Prices $prices): void
    {
    }

    public function actionShow(Prices $prices): string
    {
        return $prices->total;
    }

    public function renderShow(): void
    {
    }

    public function handleDelete(int $id): void
    {
    }

    protected function createComponentOrder(): Form
    {
        $form = new Form();
        $form->onSuccess[] = [$this, 'ordered'];

        return $form;
    }

    public function ordered(Form $form): void
    {
    }

    public function never(): void
    {
    }
}
