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
	// randSource is a source of pseudo-random numbers.
	// Uses current Unix time as seed for better uniqueness.
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange uses randSource to generate random numbers.
	randRange = rand.New(randSource)
)

// getTestParcel returns a test parcel with predefined data.
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete verifies adding, retrieving, and deleting a parcel.
func TestAddGetDelete(t *testing.T) {
	// Setup
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// Add parcel
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.Greater(t, id, 0)

	// Retrieve parcel
	storedParcel, err := store.Get(id)
	require.NoError(t, err)
	parcel.Number = id
	require.Equal(t, parcel, storedParcel)

	// Delete parcel
	err = store.Delete(id)
	require.NoError(t, err)

	// Verify deletion
	_, err = store.Get(id)
	require.Error(t, err)
}

// TestSetAddress checks if the parcel address can be updated.
func TestSetAddress(t *testing.T) {
	// Setup
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// Add parcel
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.Greater(t, id, 0)

	// Update address
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err)

	// Verify update
	p, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newAddress, p.Address)
}

// TestSetStatus checks if the parcel status can be updated.
func TestSetStatus(t *testing.T) {
	// Setup
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// Add parcel
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.Greater(t, id, 0)

	// Update status
	err = store.SetStatus(id, ParcelStatusSent)
	require.NoError(t, err)

	// Verify status update
	p, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, ParcelStatusSent, p.Status)
}

// TestGetByClient verifies retrieving parcels by client ID.
func TestGetByClient(t *testing.T) {
	// Setup
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}
	client := randRange.Intn(10_000_000)

	// Assign same client ID
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// Add parcels
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.Greater(t, id, 0)
		parcels[i].Number = id
		parcelMap[id] = parcels[i]
	}

	// Get parcels by client
	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)
	assert.Len(t, storedParcels, len(parcels))

	// Verify each parcel matches expected
	for _, parcel := range storedParcels {
		expected, ok := parcelMap[parcel.Number]
		assert.True(t, ok)
		assert.Equal(t, expected, parcel)
	}
}
