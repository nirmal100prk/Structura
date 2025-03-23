package repository

import (
	"context"
	"errors"
	"golang-test/internal/models"
	"golang-test/pkg/common"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (db *DbClient) CreateProperty(ctx context.Context, req models.CreatePropertyRequest) (*models.CreatePropertyResponse, error) {
	response := &models.CreatePropertyResponse{}

	userData := common.GetUserFromContext(ctx)
	if userData == nil {
		response.Message = "operation failed due to internal error"
		log.Println("failed to get user from context")
		return response, nil
	}

	errMsg, addressId, err := db.CreateAddress(ctx, models.Address{
		CityId:      req.CityId,
		HouseNumber: req.HouseNumber,
		StreetName:  req.StreetName,
		PostalCode:  req.PostalCode,
	})
	if err != nil {
		return nil, err
	}
	if errMsg != nil {
		response.Message = *errMsg
		return response, nil
	}

	query := `insert into tbl_mst_property(
  description, 
  property_type_id, address_id, owner_id, 
  price, size, property_status_id
) 
values 
  (
    @description,  @property_type_id, 
    @address_id,@owner_id,@price,@size,@property_status_id
  ) returning property_id;
`
	args := pgx.NamedArgs{
		"description":        req.Description,
		"property_type_id":   req.PropertyTypeId,
		"address_id":         *addressId,
		"owner_id":           userData.UserId,
		"price":              req.Price,
		"size":               req.Size,
		"property_status_id": int32(common.Available),
	}

	var propertyId int64
	err = db.Conn.QueryRow(ctx, query, args).Scan(&propertyId)
	if err != nil {

		log.Println("CreateProperty QUERY failed: " + err.Error())
		return nil, err
	}

	response.PropertyId = propertyId
	response.Success = true
	return response, nil
}

func (db *DbClient) CreateAddress(ctx context.Context, req models.Address) (*string, *int32, error) {

	query := `insert into tbl_mst_address(
  city_id, house_number, 
  street_name, postal_code
) 
values 
  (
    @city_id, @house_number, @street_name, 
    @postal_code
  ) returning address_id;
`
	args := pgx.NamedArgs{
		"city_id":      req.CityId,
		"house_number": req.HouseNumber,
		"street_name":  req.StreetName,
		"postal_code":  req.PostalCode,
	}

	var addressId int32
	err := db.Conn.QueryRow(ctx, query, args).Scan(&addressId)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == string(common.UniqueConstraint) {
				message := "Address already exists"
				return &message, nil, nil
			}
		}

		log.Println("CreateAddress QUERY failed: " + err.Error())
		return nil, nil, err
	}

	return nil, &addressId, nil
}

func (db *DbClient) updateAddress(ctx context.Context, req models.Address, tx pgx.Tx) error {

	query := `update tbl_mst_address
  set city_id=@city_id, house_number=@house_number, 
  street_name=@street_name, postal_code=@postal_code
    where address_id= @address_id;
`
	args := pgx.NamedArgs{
		"city_id":      req.CityId,
		"house_number": req.HouseNumber,
		"street_name":  req.StreetName,
		"postal_code":  req.PostalCode,
		"address_id":   req.AddressId,
	}

	var addressId int32
	err := tx.QueryRow(ctx, query, args).Scan(&addressId)
	if err != nil {
		log.Println("UpdateAddress QUERY failed: " + err.Error())
		return err
	}

	return nil
}

func (db *DbClient) UpdateProperty(ctx context.Context, req models.UpdatePropertyRequest) (*models.UpdatePropertyResponse, error) {
	response := &models.UpdatePropertyResponse{}
	tx, err := db.Conn.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		log.Println("error beginning transaction")
		return nil, err
	}

	defer tx.Rollback(ctx)

	err = db.updateAddress(ctx, models.Address{
		AddressId:   req.AddressId,
		HouseNumber: req.HouseNumber,
		CityId:      req.CityId,
		PostalCode:  req.PostalCode,
	}, tx)
	if err != nil {
		return nil, err
	}

	query := `update tbl_mst_property
 set description=@description, price=@price, 
  size= @size, property_status_id=@property_status_id
where property_id=@property_id
returning property_id;
`
	args := pgx.NamedArgs{
		"description":        req.CityId,
		"price":              req.HouseNumber,
		"size":               req.StreetName,
		"property_status_id": req.PostalCode,
	}

	var propertyId int32
	err = tx.QueryRow(ctx, query, args).Scan(&propertyId)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == string(common.UniqueConstraint) {
				response.Message = "property address already exists"
				return response, nil
			}
		}

		log.Println("UpdateProperty QUERY failed: " + err.Error())
		return nil, err
	}

	tx.Commit(ctx)

	response.Message = "property updated successfully"
	response.Success = true
	return response, nil
}
