package models

// enforceProducersConsumers computes the producers and consumers for each product
// based on the inputs and outputs of all tasks, as well as the computed resourceTasks
// slices on resources and tasks.
func (stager *Stager) enforceProducersConsumers() {
	stage := stager.stage

	// reset producers and consumers
	for _, product := range stage.GetInstancesSorted[*Product]() {
		product.producers = nil
		product.consumers = nil
	}

	for _, task := range stage.GetInstancesSorted[*Task]() {
		// consumers are computed from [models.Task.Inputs]
		for _, product := range task.Inputs {
			product.consumers = append(product.consumers, task)
		}

		// producers are computed from [models.Task.Outputs]
		for _, product := range task.Outputs {
			product.producers = append(product.producers, task)
		}
	}

	// reset and rebuild resourceTasks on resources and tasks
	for _, resource := range stage.GetInstancesSorted[*Resource]() {
		resource.resourceTasks = nil
	}
	for _, task := range stage.GetInstancesSorted[*Task]() {
		task.resourceTasks = nil
	}
	for _, rt := range stage.GetInstancesSorted[*ResourceTask]() {
		if rt.Resource != nil {
			rt.Resource.resourceTasks = append(rt.Resource.resourceTasks, rt)
		}
		if rt.Task != nil {
			rt.Task.resourceTasks = append(rt.Task.resourceTasks, rt)
		}
	}
}
