<?php

namespace App;

use Symfony\Component\Form\Forms;

function forms(string $title, int $pages): void
{
    $factory = Forms::createFormFactory();
    $empty = $factory->create(ReportType::class);
    $before = $empty->getData();
    $submitted = $empty->submit(['title' => $title, 'pages' => (string) $pages]);
    $after = $empty->getData();
    $filled = $factory->create(ReportType::class, new Report($title, $pages));
    $data = $filled->getData();
    $named = $factory->createNamed('report', ReportType::class);
    $namedData = $named->getData();
    $builder = $factory->createBuilder(ReportType::class, new Report());
    $builderData = $builder->getData();
    $form = $builder->getForm();
    $formData = $form->getData();
}
