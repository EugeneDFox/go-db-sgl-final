package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	require.NoError(t, err, "failed to connect to DB")
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	parcel.Number, err = store.Add(parcel)
	require.NoError(t, err, "failed to add parcel")
	require.NotEmpty(t, parcel.Number, "parcel.Number is empty after Add()")

	// get
	// получите только что добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel
	stored, err := store.Get(parcel.Number)
	require.NoError(t, err, "failed to get parcel %d", parcel.Number)
	assert.Equal(t, parcel, stored, "mismatch for parcel %d", parcel.Number)
	// delete
	// удалите добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что посылку больше нельзя получить из БД
	err = store.Delete(parcel.Number)
	require.NoError(t, err, "failed to delete parcel %d", parcel.Number)
	_, err = store.Get(parcel.Number)
	require.Error(t, err, "Get() returned nil after delete for parcel %d", parcel.Number)
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	require.NoError(t, err, "failed to connect to DB")
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()
	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	parcel.Number, err = store.Add(parcel)
	require.NoError(t, err, "failed to add parcel")
	require.NotEmpty(t, parcel.Number, "parcel.Number is empty after Add()")
	// set address
	// обновите адрес, убедитесь в отсутствии ошибки
	newAddress := "new test address"
	err = store.SetAddress(parcel.Number, newAddress)
	require.NoError(t, err, "failed to update address for parcel %d", parcel.Number)
	// check
	// получите добавленную посылку и убедитесь, что адрес обновился
	stored, err := store.Get(parcel.Number)
	require.NoError(t, err, "error when receiving the parcel ID=%d after updating the address", parcel.Number)
	assert.Equal(t, newAddress, stored.Address, "address not updated for parcel %d", parcel.Number)

	err = store.Delete(parcel.Number)
	require.NoError(t, err, "failed to delete parcel %d", parcel.Number)
	_, err = store.Get(parcel.Number)
	require.Error(t, err, "Get() returned nil after delete for parcel %d", parcel.Number)
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	require.NoError(t, err, "failed to connect to DB")
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()
	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	parcel.Number, err = store.Add(parcel)
	require.NoError(t, err, "failed to add parcel")
	require.NotEmpty(t, parcel.Number, "parcel.Number is empty after Add()")
	// set status
	// обновите статус, убедитесь в отсутствии ошибки
	err = store.SetStatus(parcel.Number, parcel.Status)
	require.NoError(t, err, "error updating the status for sending ID=%d", parcel.Number)
	// check
	// получите добавленную посылку и убедитесь, что статус обновился
	stored, err := store.Get(parcel.Number)
	require.NoError(t, err, "error when receiving the parcel ID=%d after updating the status", parcel.Number)
	assert.Equal(t, parcel.Status, stored.Status)

	err = store.Delete(parcel.Number)
	require.NoError(t, err, "failed to delete parcel %d", parcel.Number)
	_, err = store.Get(parcel.Number)
	require.Error(t, err, "Get() returned nil after delete for parcel %d", parcel.Number)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	require.NoError(t, err, "failed to connect to DB")
	defer db.Close()
	store := NewParcelStore(db)
	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i]) // добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
		require.NoError(t, err, "error when adding a parcel %d the Add() method returned an error", i)
		// обновляем идентификатор добавленной у посылки
		parcels[i].Number = id
		require.NotZero(t, parcels[i].Number, "after adding, the Number field must be filled in for sending %d", i)
		// сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[id] = parcels[i]
	}

	// get by client
	storedParcels, err := store.GetByClient(client) // получите список посылок по идентификатору клиента, сохранённого в переменной client
	// убедитесь в отсутствии ошибки
	// убедитесь, что количество полученных посылок совпадает с количеством добавленных
	require.NoError(t, err, "error when receiving parcels for the customer %d", client)
	assert.Equal(t, len(storedParcels), len(parcels), "the number of parcels received (%d) does not match the expected (%d) for the customer %d",
		len(storedParcels), len(parcels), client)
	// check

	// в parcelMap лежат добавленные посылки, ключ - идентификатор посылки, значение - сама посылка
	// убедитесь, что все посылки из storedParcels есть в parcelMap
	// убедитесь, что значения полей полученных посылок заполнены верно
	for _, stored := range storedParcels {
		expected, ok := parcelMap[stored.Number]
		assert.True(t, ok, "package number %d was not found in the original set (customer=%d)", stored.Number, client)
		assert.Equal(t, expected.Client, stored.Client, "the Client field does not match for parcel %d: expected=%d, actual=%d", stored.Number, expected.Client, stored.Client)
		assert.Equal(t, expected.Address, stored.Address, "the Address field does not match for parcel %d: expected='%s', actual='%s'", stored.Number, expected.Address, stored.Address)
		assert.Equal(t, expected.Status, stored.Status, "the Status field does not match for parcel %d: expected='%s', actual='%s'", stored.Number, expected.Status, stored.Status)
	}
	for i := 0; i < len(parcels); i++ {
		err = store.Delete(parcels[i].Number)
		require.NoError(t, err, "error when deleting a parcel with ID %d: the Delete() method returned an error", parcels[i].Number)
		_, err = store.Get(parcels[i].Number)
		require.Error(t, err, "after deleting the parcel with ID %d, the Get() method should return an error, but returned nil", parcels[i].Number)
	}

}
