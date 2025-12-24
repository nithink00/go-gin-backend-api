package main

import (
	"net/http"
	"rest-api-go/internal/database"
	"strconv"

	"github.com/gin-gonic/gin"
)

// @Summary Join an event
// @Description Register a user as an attendee for an event
// @Tags attendees
// @Accept json
// @Produce json
// @Param id path int true "Event ID"
// @Param user body map[string]int true "User ID (JSON: {user_id: 1})"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /events/{id}/join [post]
func (app *application) joinEvent(c *gin.Context) {
	eventId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Event ID"})
		return
	}

	var req struct {
		UserId int `json:"user_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	attendee := database.Attendee{
		UserId:  req.UserId,
		EventId: eventId,
	}

	if _, err := app.models.Attendees.Insert(&attendee); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to join event"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Successfully joined event", "data": attendee})
}

// @Summary Leave an event
// @Description Remove a user from an event's attendee list
// @Tags attendees
// @Accept json
// @Produce json
// @Param id path int true "Event ID"
// @Param user body map[string]int true "User ID (JSON: {user_id: 1})"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /events/{id}/leave [delete]
func (app *application) leaveEvent(c *gin.Context) {
	eventId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Event ID"})
		return
	}
	
	// For simplicity, we assume user_id is passed in body for now, 
	// or we properly extract it from JWT if middleware was fully enforced.
	// Let's use body for consistency with joinEvent for now.
	var req struct {
		UserId int `json:"user_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := app.models.Attendees.Delete(req.UserId, eventId); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to leave event"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully left event"})
}

// @Summary Get event attendees
// @Description Retrieve a list of attendees for a specific event
// @Tags attendees
// @Produce json
// @Param id path int true "Event ID"
// @Success 200 {array} database.User
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /events/{id}/attendees [get]
func (app *application) getEventAttendees(c *gin.Context) {
	eventId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Event ID"})
		return
	}

	attendees, err := app.models.Attendees.GetAttendeesByEvent(eventId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch attendees"})
		return
	}

	c.JSON(http.StatusOK, attendees)
}
