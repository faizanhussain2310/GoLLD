package controller

import (
	"parking-lot/parkingLot"
	"parking-lot/parkingLevel"
	"parking-lot/parkingSpot"
	"fmt"
)

type AdminController struct {
	parkingLotService *parkingLot.ParkingLotService
	parkingLevelService *parkingLevel.ParkingLevelService
	parkingSpotsService *parkingSpot.ParkingSpotService
}

func NewAdminController(parkingLotService *parkingLot.ParkingLotService, parkingLevelService *parkingLevel.ParkingLevelService, parkingSpotsService *parkingSpot.ParkingSpotService) *AdminController {
	return &AdminController{
		parkingLotService: parkingLotService,
		parkingLevelService: parkingLevelService,
		parkingSpotsService: parkingSpotsService,
	}
}

func (ac *AdminController) AddParkingLot(id, name string, parkingLevels []*parkingLevel.ParkingLevel) error {
	err := ac.parkingLotService.CreateParkingLot(id, name, parkingLevels)
	if err != nil {
		return err
	}
	return nil
}

func (ac *AdminController) AddParkingLevel(parkingLotID, parkingLevelId string, levelNumber int, parkingSpots []*parkingSpot.ParkingSpot) error {
	parkingLot, err := ac.parkingLotService.GetParkingLot(parkingLotID)
	if err != nil {
		return err
	}
	if parkingLot == nil {
		return fmt.Errorf("parking lot not found")
	}
	
	err = ac.parkingLevelService.AddParkingLevel(parkingLotID, parkingLevelId, levelNumber, parkingSpots)
	if err != nil {
		return err
	}
	return nil
}

func (ac *AdminController) AddParkingSpot(parkingLevelId string, parkingSpotId string, spotType string) error {
	parkingLevel, err := ac.parkingLevelService.GetParkingLevel(parkingLevelId)
	if err != nil {
		return err
	}
	if parkingLevel == nil {
		return fmt.Errorf("parking level not found")
	}
	
	err = ac.parkingSpotsService.AddParkingSpot(parkingLevelId, parkingSpotId, spotType)
	if err != nil {
		return err
	}
	return nil
}
