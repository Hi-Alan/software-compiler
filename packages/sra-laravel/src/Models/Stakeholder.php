<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Models;

use Illuminate\Database\Eloquent\Model;
use SoftwareCompiler\SraLaravel\Support\SubjectType;

/**
 * L2-E stakeholder edge: (entity, role_code, subject_type, subject_id).
 *
 * Cardinality N: multiple rows may share the same (entity, role_code).
 * Subject polymorphism: user | org.
 */
class Stakeholder extends Model
{
    protected $table = 'sra_stakeholders';

    protected $fillable = [
        'entity_type',
        'entity_id',
        'role_code',
        'subject_type',
        'subject_id',
    ];

    public function isUser(): bool
    {
        return $this->subject_type === SubjectType::User->value;
    }

    public function isOrg(): bool
    {
        return $this->subject_type === SubjectType::Org->value;
    }

    public function subjectTypeEnum(): ?SubjectType
    {
        return SubjectType::tryFrom((string) $this->subject_type);
    }
}
