package main

import (
	"event-app/internal/database"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// @Tags			Events
// @Summary 		Create event
// @Description		Creates a new event for the authenticated user
// @Accept			json
// @Produce			json
// @Param			event body database.Event true "Event payload"
// @Success			201	{object} database.Event
// @Router			/api/v1/events [post]
// @Security		BearerAuth
func (app *application) createEvent(ctx *gin.Context) {
	var event database.Event

	if err := ctx.ShouldBind(&event); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	user := app.GetUserFromContext(ctx)
	event.OwnerId = user.Id

	err := app.models.Events.Insert(&event)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create event"})
		return
	}

	ctx.JSON(http.StatusCreated, event)

}

// @Tags			Events
// @Summary 		Get all events
// @Description 	Retrieves a list of all available events from the system. Returns an array of event objects
// @Accept			json
// @Produce			json
// @Success			200	{object} []database.Event
// @Router 			/api/v1/events [get]
func (app *application) getEvents(ctx *gin.Context) {
	events, err := app.models.Events.GetAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve events"})
	}

	ctx.JSON(http.StatusOK, events)
}

// @Tags 			Events
// @Summary 		Get event by ID
// @Description		Retrieves a single event by its ID
// @Accept			json
// @Produce 		json
// @Param 			id path int true "Event ID"
// @Success 		200 {object} database.Event "Event retrieved successfully"
// @Router			/api/v1/events/{id} [get]
func (app *application) getEvent(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	event, err := app.models.Events.Get(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve event"})
		return
	}

	if event == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return
	}

	ctx.JSON(http.StatusOK, event)
}

// @Summary		Updates an existing event
// @Description	Updates an existing event
// @Tags		Events
// @Accept		json
// @Produce		json
// @Param		id		path 	 int			 true	"Event ID"
// @Param		event	body	 database.Event	 true	"Event"
// @Success		200		{object} database.Event
// @Router		/api/v1/events/{id} [put]
// @Security	BearerAuth
func (app *application) updateEvent(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
	}

	existingEvent, err := app.models.Events.Get(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve event"})
		return
	}

	if existingEvent == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return
	}

	user := app.GetUserFromContext(ctx)
	if existingEvent.OwnerId != user.Id {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "You aren't authorized to update this event"})
		return
	}

	updateEvent := &database.Event{}
	if err := ctx.ShouldBindJSON(updateEvent); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	updateEvent.Id = id

	if err := app.models.Events.Update(updateEvent); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update event"})
	}

	ctx.JSON(http.StatusOK, updateEvent)
}

// @Summary		Deletes an existing event
// @Description	Deletes an existing event
// @Tags		Events
// @Accept		json
// @Produce		json
// @Param		id	path int true "Event ID"
// @Success		204
// @Router		/api/v1/events/{id} [delete]
// @Security	BearerAuth
func (app *application) deleteEvent(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	existingEvent, err := app.models.Events.Get(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve event"})
		return
	}

	if existingEvent == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return
	}

	user := app.GetUserFromContext(ctx)
	if existingEvent.OwnerId != user.Id {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "You aren't authorized to delete this event"})
	}

	if err := app.models.Events.Delete(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve event"})
		return
	}

	ctx.JSON(http.StatusNoContent, nil)
}

// AddAttendeeToEvent adds an attendee to an event
// @Summary		Adds an attendee to an event
// @Description	Adds an attendee to an event
// @Tags		Attendees
// @Accept		json
// @Produce		json
// @Param		id		path 	int 	true 	"Event ID"
// @Param		userId	path 	int 	true 	"User ID"
// @Success		201		{object}	database.Attendee
// @Router		/api/v1/events/{id}/attendees/{userId} [post]
// @Security	BearerAuth
func (app *application) createAttendee(ctx *gin.Context) {
	eventId, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		/*
			Always return, code keeps running any may crash
			Without a return, the code keeps running and tries to use nil values
		*/
		return
	}

	userId, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user Id"})
		return
	}

	event, err := app.models.Events.Get(eventId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve event"})
		return
	}

	if event == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return
	}

	userToAdd, err := app.models.Users.Get(userId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user"})
		return
	}

	if userToAdd == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	user := app.GetUserFromContext(ctx)
	if user.Id != userToAdd.Id {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "You aren't authorized to  this event"})
		return
	}

	existingAttendee, err := app.models.Attendees.GetByEventAndUser(eventId, userId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve attendee"})
		return
	}

	if existingAttendee != nil {
		ctx.JSON(http.StatusConflict, gin.H{"error": "Attendee already exists"})
		return
	}

	attendee := database.Attendee{
		EventId: event.Id,
		UserId:  user.Id,
	}
	_, err = app.models.Attendees.Insert(&attendee)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create attendee"})
	}

	ctx.JSON(http.StatusCreated, attendee)

}

// @Summary			Returns all attendees for a given event
// @Description		Returns all attendees for a given event
// @Tags			Attendees
// @Accept			json
// @Produce			json
// @Param			id	path		int	true	"Event ID"
// @Success			200	{object}	[]database.User
// @Router			/api/v1/events/{id}/attendees [get]
func (app *application) getAttendeesByEvent(ctx *gin.Context) {
	eventId, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid attendee ID"})
	}

	users, err := app.models.Attendees.GetAttendeesByEvent(eventId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve attendee for events"})
		return
	}

	ctx.JSON(http.StatusOK, users)
}

// @Summary			Returns all events for a given attendee
// @Description		Returns all events for a given attendee
// @Tags			Attendees
// @Accept			json
// @Produce			json
// @Param			id	path  int true "Attendee ID"
// @Success			200	{object} []database.Event
// @Router			/api/v1/attendees/{id}/events [get]
func (app *application) getEventsByAttendee(ctx *gin.Context) {
	attendeeId, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid attendee ID"})
		return
	}

	events, err := app.models.Attendees.GetEventsByAttendee(attendeeId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve events"})
		return
	}

	ctx.JSON(http.StatusOK, events)

}

// @Summary			Deletes an attendee from an event
// @Description		Deletes an attendee from an event
// @Tags			Attendees
// @Accept			json
// @Produce			json
// @Param			id		path	int	true	"Event ID"
// @Param			userId	path	int	true	"User ID"
// @Success			204
// @Router			/api/v1/events/{id}/attendees/{userId} [delete]
// @Security		BearerAuth
func (app *application) deleteAttendee(ctx *gin.Context) {
	eventId, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	user := app.GetUserFromContext(ctx)

	userId, err := strconv.Atoi(ctx.Param("userId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	if user.Id != userId {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "You aren't authorized to delete this attendee"})
		return
	}

	err = app.models.Attendees.Delete(eventId, userId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete attendee"})
		return
	}

	ctx.JSON(http.StatusNoContent, nil)
}
