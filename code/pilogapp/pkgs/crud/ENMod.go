package crud

import (
	"context"
	"database/sql"
	"errors"
)

// ENModRecord Callsign is not UUID
// TODO: Move this into an iternals/models folder. (Just get something working for now though)
type ENModRecord struct {
	RecordType             string `json:"record_type" db:"record_type"`
	UniqueSystemIdentifier int64  `json:"unique_system_identifier" db:"unique_system_identifier"`

	UlsFileNumber sql.NullString `json:"uls_file_number" db:"uls_file_number"`
	EbfNumber     sql.NullString `json:"ebf_number" db:"ebf_number"`

	CallSign   string         `json:"call_sign" db:"call_sign"`
	EntityType sql.NullString `json:"entity_type" db:"entity_type"`
	LicenseeID sql.NullString `json:"licensee_id" db:"licensee_id"`

	EntityName sql.NullString `json:"entity_name" db:"entity_name"`
	FirstName  sql.NullString `json:"first_name" db:"first_name"`
	MI         sql.NullString `json:"mi" db:"mi"`
	LastName   sql.NullString `json:"last_name" db:"last_name"`
	Suffix     sql.NullString `json:"suffix" db:"suffix"`

	Phone sql.NullString `json:"phone" db:"phone"`
	Fax   sql.NullString `json:"fax" db:"fax"`
	Email sql.NullString `json:"email" db:"email"`

	StreetAddress sql.NullString `json:"street_address" db:"street_address"`
	City          sql.NullString `json:"city" db:"city"`
	State         sql.NullString `json:"state" db:"state"`
	ZipCode       sql.NullString `json:"zip_code" db:"zip_code"`
	POBox         sql.NullString `json:"po_box" db:"po_box"`
	AttentionLine sql.NullString `json:"attention_line" db:"attention_line"`

	SGIN sql.NullString `json:"sgin" db:"sgin"`
	FRN  sql.NullString `json:"frn" db:"frn"`

	ApplicantTypeCode  sql.NullString `json:"applicant_type_code" db:"applicant_type_code"`
	ApplicantTypeOther sql.NullString `json:"applicant_type_other" db:"applicant_type_other"`

	StatusCode sql.NullString `json:"status_code" db:"status_code"`
	StatusDate sql.NullTime   `json:"status_date" db:"status_date"`

	LicCategoryCode sql.NullString `json:"lic_category_code" db:"lic_category_code"`
	LinkedLicenseID sql.NullString `json:"linked_license_id" db:"linked_license_id"`
	LinkedCallsign  sql.NullString `json:"linked_callsign" db:"linked_callsign"`
}

func GetENModByUniqueSystemIdentifier(ctx context.Context, db *sql.DB, id int64) (*ENModRecord, error) {
	const q = `
SELECT
  record_type,
  unique_system_identifier,
  uls_file_number,
  ebf_number,
  call_sign,
  entity_type,
  licensee_id,
  entity_name,
  first_name,
  mi,
  last_name,
  suffix,
  phone,
  fax,
  email,
  street_address,
  city,
  state,
  zip_code,
  po_box,
  attention_line,
  sgin,
  frn,
  applicant_type_code,
  applicant_type_other,
  status_code,
  status_date,
  lic_category_code,
  linked_license_id,
  linked_callsign
FROM ENMod
WHERE unique_system_identifier = ?;
`
	var r ENModRecord
	err := db.QueryRowContext(ctx, q, id).Scan(
		&r.RecordType,
		&r.UniqueSystemIdentifier,
		&r.UlsFileNumber,
		&r.EbfNumber,
		&r.CallSign,
		&r.EntityType,
		&r.LicenseeID,
		&r.EntityName,
		&r.FirstName,
		&r.MI,
		&r.LastName,
		&r.Suffix,
		&r.Phone,
		&r.Fax,
		&r.Email,
		&r.StreetAddress,
		&r.City,
		&r.State,
		&r.ZipCode,
		&r.POBox,
		&r.AttentionLine,
		&r.SGIN,
		&r.FRN,
		&r.ApplicantTypeCode,
		&r.ApplicantTypeOther,
		&r.StatusCode,
		&r.StatusDate,
		&r.LicCategoryCode,
		&r.LinkedLicenseID,
		&r.LinkedCallsign,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	return &r, nil
}
